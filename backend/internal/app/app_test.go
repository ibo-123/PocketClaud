
package app

import "testing"

func TestStatus(t *testing.T) {
    got := Status()
    want := "PocketCloud is running"

    if got != want {
        t.Errorf("Status() = %q, want %q", got, want)
    }
}
