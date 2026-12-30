package routes

import (
	"go.laravel.com/broadcast"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
)

// Channels says who may listen to what. Laravel serves POST /broadcasting/auth
// with it, where a client asks to join.
func Channels(channel *routing.Channels) {
	channel.Private("tickets.{ticket}", func(r *web.Request, user *models.User) (bool, error) {
		if !user.IsStaff() || user.SuspendedAt != nil {
			return false, nil
		}
		_, err := model.FromRoute[models.Ticket](r)

		return err == nil, err
	})
	channel.Presence("teams.{team}", func(r *web.Request, user *models.User) (*broadcast.Member, error) {
		team, err := model.FromRoute[models.Team](r)
		if err != nil {
			return nil, err
		}
		in, err := model.Related[models.TeamMember](&team, "members").WhereEq("users.id", user.ID).Exists(r)
		if err != nil || !in || user.SuspendedAt != nil {
			return nil, err
		}

		return &broadcast.Member{ID: user.AuthIdentifier(), Info: map[string]string{"name": user.Name}}, nil
	})
}
