package handler

import (
	"context"
	"testing"
)

func TestContext(t *testing.T) {
	ctx := context.Background()
	err := testFunc(ctx)
	if err != nil {
		t.Errorf("Error: %v", err)
	}
}

func testFunc(ctx context.Context) error {
	return nil
}
