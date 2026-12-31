package attachments

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/files"
	"app/models"
	"app/policies"
	"app/responses"
)

type StoreAttachments struct {
	Files []*web.Upload `json:"files"`
	Note  *string       `json:"note"`
}

func (f *StoreAttachments) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Files, rule.Required, rule.Max(5),
			rule.Each(rule.Mimes("pdf", "png", "jpg", "txt"), rule.Max(5120))),
		rule.Field(&f.Note, rule.Max(200)),
	)
}

// Store hangs files on a ticket.
func Store(r *web.Request) *web.Response {
	ticket, err := models.Tickets().FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreAttachments]()
	if err != nil {
		return web.Fail(err)
	}

	if err := files.Named(form.Files...); err != nil {
		return web.Fail(err)
	}

	attachments := make([]models.Attachment, 0, len(form.Files))
	var paths []string
	for _, file := range form.Files {
		path, err := file.Store(r, storage.From(r), "attachments")
		if err != nil {
			return web.Fail(files.Undo(r, err, storage.From(r), paths...))
		}
		paths = append(paths, path)

		attachments = append(attachments, models.Attachment{
			Name:        file.Name,
			Path:        path,
			ContentType: file.ContentType(),
			Size:        file.Size,
		})
	}
	if err := model.CreateManyRelated(r, &ticket, attachments); err != nil {
		return web.Fail(files.Undo(r, err, storage.From(r), paths...))
	}

	return responses.List(attachments).WithStatus(201)
}

// Show downloads a file.
func Show(r *web.Request) *web.Response {
	attachment, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.DiskDownload(storage.From(r), attachment.Path, attachment.Name)
}

func Destroy(r *web.Request) *web.Response {
	attachment, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.DeleteAttachment(&attachment)); err != nil {
		return web.Fail(err)
	}

	if err := files.Remove(r, attachment); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// find finds a file, as long as the caller could find what it hangs on.
func find(r *web.Request) (models.Attachment, error) {
	attachment, err := model.Query[models.Attachment]().With("attachable").FromRoute(r)
	if err != nil {
		return attachment, err
	}

	switch owner := attachment.Attachable.(type) {
	case *models.Ticket:
		_, err = models.Tickets().Find(r, owner.ID)
	case *models.Comment:
		_, err = models.Comments().Find(r, owner.ID)
	case *models.Article:
		err = auth.Authorize(r, models.ViewArticle(owner))
	default:
		err = &web.Error{Status: http.StatusNotFound}
	}

	return attachment, err
}
