// Package files deletes stored files together with what they belong to.
package files

import (
	"context"
	"log/slog"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/models"
)

// Remove deletes attachments with their files. Otherwise what somebody deleted
// would stay on the disk, where nobody can find it to delete it.
func Remove(ctx context.Context, attachments ...models.Attachment) error {
	for _, attachment := range attachments {
		if err := model.Delete(ctx, &attachment); err != nil {
			return err
		}
		if err := After(ctx, storage.From(ctx), &attachment.Path); err != nil {
			return err
		}
	}

	return nil
}

// After deletes a file once the transaction is over, because a file does not
// come back when the transaction does not hold. There may be no file. A file that
// stays is only logged, because everything else is done by then.
func After(ctx context.Context, disk *storage.Disk, path *string) error {
	if path == nil {
		return nil
	}

	return db.AfterCommit(ctx, func(ctx context.Context) error {
		if err := disk.Delete(ctx, *path); err != nil {
			slog.ErrorContext(ctx, "a file was not deleted", "path", *path, "error", err)
		}

		return nil
	})
}

// Undo takes new files away again when what they were for failed with err, which
// it returns. The client may have hung up, and the files go all the same.
func Undo(ctx context.Context, err error, disk *storage.Disk, paths ...string) error {
	ctx = context.WithoutCancel(ctx)
	if failed := disk.DeleteMany(ctx, paths); failed != nil {
		slog.ErrorContext(ctx, "new files were not deleted", "paths", paths, "error", failed)
	}

	return err
}
