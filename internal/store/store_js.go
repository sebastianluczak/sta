//go:build js

package store

import (
	"errors"
	"fmt"
	"io/fs"
	"syscall/js"
)

// storageKey names the localStorage entry that holds the state in a browser.
const storageKey = "sta.state"

func defaultLocation() (string, error) { return storageKey, nil }

// withStorage runs fn on window.localStorage. Browsers throw, rather than return an error, when storage is blocked
// (a sandboxed iframe, private mode) or full, and an uncaught js.Error would kill the game, so it becomes an error.
func withStorage(fn func(storage js.Value) js.Value) (result js.Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("browser storage: %v", r)
		}
	}()
	storage := js.Global().Get("localStorage")
	if !storage.Truthy() {
		return js.Undefined(), errors.New("browser storage: localStorage is unavailable")
	}
	return fn(storage), nil
}

func readBlob(path string) ([]byte, error) {
	value, err := withStorage(func(storage js.Value) js.Value { return storage.Call("getItem", path) })
	if err != nil {
		return nil, err
	}
	if value.IsNull() || value.IsUndefined() {
		return nil, fs.ErrNotExist
	}
	return []byte(value.String()), nil
}

// quarantine keeps an unreadable value under path + ".corrupt" and clears path, as the file version does with the file.
func quarantine(path string) {
	_, _ = withStorage(func(storage js.Value) js.Value {
		if value := storage.Call("getItem", path); !value.IsNull() {
			storage.Call("setItem", path+".corrupt", value)
		}
		storage.Call("removeItem", path)
		return js.Undefined()
	})
}

func writeBlob(path string, data []byte) error {
	_, err := withStorage(func(storage js.Value) js.Value {
		storage.Call("setItem", path, string(data))
		return js.Undefined()
	})
	if err != nil {
		return fmt.Errorf("write state: %w", err)
	}
	return nil
}
