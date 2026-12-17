package flowcore

import (
	"context"
	"sync"
)

type transactionCallback struct {
	commit  func(context.Context) error
	cleanup func()
}

type transactionFrame struct {
	dbName    string
	parent    *transactionFrame
	mu        sync.Mutex
	callbacks []transactionCallback
	closed    bool
}

type transactionFrameKey struct{}

func newTransactionFrame(ctx context.Context, dbName string) (context.Context, *transactionFrame) {
	parent, _ := ctx.Value(transactionFrameKey{}).(*transactionFrame)
	frame := &transactionFrame{dbName: dbName, parent: parent}
	return context.WithValue(ctx, transactionFrameKey{}, frame), frame
}

func registerTransactionCallbacks(ctx context.Context, dbName string, commit func(context.Context) error, cleanup func()) bool {
	frame, _ := ctx.Value(transactionFrameKey{}).(*transactionFrame)
	for ; frame != nil; frame = frame.parent {
		if frame.dbName != dbName {
			continue
		}
		frame.mu.Lock()
		defer frame.mu.Unlock()
		if frame.closed {
			return false
		}
		frame.callbacks = append(frame.callbacks, transactionCallback{commit: commit, cleanup: cleanup})
		return true
	}
	return false
}

func (frame *transactionFrame) takeCallbacks() []transactionCallback {
	frame.mu.Lock()
	defer frame.mu.Unlock()
	frame.closed = true
	callbacks := frame.callbacks
	frame.callbacks = nil
	return callbacks
}

func cleanupTransactionCallbacks(callbacks []transactionCallback) {
	// Defer each cleanup so a panic in one does not prevent the others.
	for i := len(callbacks) - 1; i >= 0; i-- {
		if callbacks[i].cleanup != nil {
			defer callbacks[i].cleanup()
		}
	}
}

func (frame *transactionFrame) cleanup() {
	cleanupTransactionCallbacks(frame.takeCallbacks())
}

func (frame *transactionFrame) commit(ctx context.Context) error {
	callbacks := frame.takeCallbacks()
	defer cleanupTransactionCallbacks(callbacks)
	for _, callback := range callbacks {
		if callback.commit != nil {
			if err := callback.commit(ctx); err != nil {
				return err
			}
		}
	}
	return nil
}

func (frame *transactionFrame) transfer() bool {
	callbacks := frame.takeCallbacks()
	for parent := frame.parent; parent != nil; parent = parent.parent {
		if parent.dbName != frame.dbName {
			continue
		}
		parent.mu.Lock()
		if !parent.closed {
			parent.callbacks = append(parent.callbacks, callbacks...)
			parent.mu.Unlock()
			return true
		}
		parent.mu.Unlock()
		break
	}
	cleanupTransactionCallbacks(callbacks)
	return false
}
