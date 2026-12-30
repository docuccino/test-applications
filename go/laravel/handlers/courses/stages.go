package courses

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const (
	renumberFor = 10 * time.Second
	waitFor     = 20 * time.Millisecond
)

func byStage(_ context.Context, q *model.Builder[models.Course], value any, _ string) (*model.Builder[models.Course], error) {
	for stage := models.StageDraft; stage <= models.StageClosed; stage++ {
		if stage.String() == fmt.Sprint(value) {
			return q.WhereEq("stage", int(stage)), nil
		}
	}

	return nil, web.Errorf(http.StatusBadRequest, "There is no stage called %v.", value)
}
