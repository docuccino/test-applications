package courses

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const (
	renumberFor = 10 * time.Second
	waitFor     = 20 * time.Millisecond
)

func byStage(ctx context.Context, q *model.Builder[models.Course], value any, _ string) (*model.Builder[models.Course], error) {
	for stage := models.StageDraft; stage <= models.StageClosed; stage++ {
		if stage.String() == fmt.Sprint(value) {
			return q.WhereEq("stage", int(stage)), nil
		}
	}

	return nil, web.Errorf(http.StatusBadRequest, "%s", lang.Get(ctx, "There is no stage called :stage.", "stage", value))
}
