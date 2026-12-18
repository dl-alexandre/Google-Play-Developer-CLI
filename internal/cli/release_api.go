package cli

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/api/androidpublisher/v3"

	"github.com/dl-alexandre/Google-Play-Developer-CLI/internal/api"
)

// withTemporaryEdit runs a read operation that requires a Play edit and always
// attempts to delete the temporary edit before releasing the client slot.
func withTemporaryEdit(ctx context.Context, client *api.Client, svc *androidpublisher.Service, pkg string, operation func(editID string) error) error {
	if err := client.Acquire(ctx); err != nil {
		return err
	}
	defer client.Release()

	// Don't replay an insert after an ambiguous response.
	edit, err := svc.Edits.Insert(pkg, &androidpublisher.AppEdit{}).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("create temporary edit: %w", err)
	}
	if edit == nil || edit.Id == "" {
		return fmt.Errorf("create temporary edit: API returned an empty edit ID")
	}

	opErr := client.DoWithRetry(ctx, func() error {
		return operation(edit.Id)
	})
	// A cancelled monitoring run still needs to release its temporary edit.
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	cleanupErr := client.DoWithRetry(cleanupCtx, func() error {
		return svc.Edits.Delete(pkg, edit.Id).Context(cleanupCtx).Do()
	})
	if opErr != nil && cleanupErr != nil {
		return fmt.Errorf("%w (also failed to delete temporary edit %s: %w)", opErr, edit.Id, cleanupErr)
	}
	if opErr != nil {
		return opErr
	}
	if cleanupErr != nil {
		return fmt.Errorf("delete temporary edit %s: %w", edit.Id, cleanupErr)
	}
	return nil
}
