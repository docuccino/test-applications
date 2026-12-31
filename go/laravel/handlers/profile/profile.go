package profile

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/accounts"
	"app/files"
	"app/models"
	"app/responses"
)

type UpdateProfile struct {
	Name        validation.Sometimes[string]              `json:"name"`
	Email       validation.Sometimes[string]              `json:"email" transform:"lowercase"`
	Timezone    validation.Sometimes[string]              `json:"timezone"`
	Preferences validation.Sometimes[*models.Preferences] `json:"preferences"`
	// CurrentPassword is needed for another email address only. Whoever has the
	// address can reset the password, so a token alone must not change it.
	CurrentPassword string `json:"current_password"`
}

func (f *UpdateProfile) Rules(r *web.Request) (validation.Rules, error) {
	user := models.CurrentUser(r)
	email, sent := f.Email.Get()

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(2), rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]().Ignore(user)),
		rule.Field(&f.Timezone, rule.Required, rule.Timezone),
		rule.Field(&f.CurrentPassword, rule.When(sent && email != user.Email, rule.Required, auth.CurrentPassword)),
	), nil
}

// Show describes the signed-in user, their teams and how much work they have.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := model.Load(r, user, "teams"); err != nil {
		return web.Fail(err)
	}
	if err := model.LoadCount(r, user, "assigned_tickets"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(user)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateProfile]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{"name": form.Name, "email": form.Email, "timezone": form.Timezone}
	if preferences, sent := form.Preferences.Get(); sent {
		values["preferences"] = nil
		if preferences != nil {
			values["preferences"] = db.NewJSON(*preferences)
		}
	}

	user := models.CurrentUser(r)
	save := func(ctx context.Context) error { return model.Update(ctx, user, values) }
	if email, sent := form.Email.Get(); sent && email != user.Email {
		values["email_verified_at"] = nil
		err = accounts.IfUnchanged(r, user, save)
	} else {
		err = save(r)
	}
	if err != nil {
		return web.Fail(responses.Taken(r, err, "email"))
	}

	return web.JSON(user)
}

type UpdatePassword struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *UpdatePassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password,
			rule.Required, rule.Password.Min(10).Letters().Numbers(), hash.Password, accounts.NoZeroByte, rule.Confirmed,
			rule.Different(&f.CurrentPassword)),
	)
}

// ChangePassword also ends every token, because one of them may be stolen.
func ChangePassword(r *web.Request) *web.Response {
	form, err := r.Validate[UpdatePassword]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	err = accounts.IfUnchanged(r, user, func(ctx context.Context) error {
		if err := model.Update(ctx, user, db.Values{"password": hashed}); err != nil {
			return err
		}
		_, err := auth.RevokeAllTokens(ctx, user)

		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

type StoreAvatar struct {
	Avatar *web.Upload `json:"avatar"`
}

func (f *StoreAvatar) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Avatar, rule.Required, rule.Image, rule.Max(2048)))
}

// StoreAvatarImage gives somebody a new picture, and deletes the one before.
func StoreAvatarImage(r *web.Request) *web.Response {
	form, err := r.Validate[StoreAvatar]()
	if err != nil {
		return web.Fail(err)
	}

	path, err := form.Avatar.Store(r, storage.Use("public"), "avatars")
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	if err := db.Transaction(r, func(ctx context.Context) error {
		// The lock makes a second picture wait, so that it finds and deletes this one.
		now, err := model.Query[models.User]().LockForUpdate().Find(ctx, user.ID)
		if err != nil {
			return err
		}
		if err := model.Update(ctx, user, db.Values{"avatar_path": path}); err != nil {
			return err
		}

		return files.After(ctx, storage.Use("public"), now.AvatarPath)
	}); err != nil {
		return web.Fail(files.Undo(r, err, storage.Use("public"), path))
	}

	link, err := storage.Use("public").URL(r, path)
	if err != nil {
		return web.Fail(err)
	}

	return web.Created(map[string]string{"url": link})
}
