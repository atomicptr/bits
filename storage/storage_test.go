package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"atomicptr.dev/bits"
)

func setupTestStorage(t *testing.T) func() {
	t.Helper()

	dir := t.TempDir()

	if err := Setup(dir); err != nil {
		t.Fatalf("Setup(%q) unexpected error: %v", dir, err)
	}

	return func() {
		storagePath = "" // reset global state between tests
		if err := os.RemoveAll(dir); err != nil {
			t.Fatalf("Setup(%q) unexpected cleanup error: %v", dir, err)
		}
	}
}

func TestSetupCreatesDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "storage")

	if err := Setup(dir); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !bits.PathExists(dir) {
		t.Error("expected directory to be created, but it does not exist")
	}

	storagePath = ""
}

func TestSetupSetsStoragePath(t *testing.T) {
	dir := t.TempDir()

	if err := Setup(dir); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	abs, err := filepath.Abs(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if storagePath != abs {
		t.Errorf("storagePath = %q, want %q", storagePath, abs)
	}

	storagePath = ""
}

func TestSetupInvalidPath(t *testing.T) {
	if err := Setup("\x00invalid"); err == nil {
		t.Error("expected error for invalid path, got nil")
	}
}

func TestSetGetString(t *testing.T) {
	cleanup := setupTestStorage(t)
	defer cleanup()

	if err := Set("greeting", "hello"); err != nil {
		t.Fatalf("Set: %v", err)
	}

	got, err := Get[string]("greeting")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}

	if got != "hello" {
		t.Errorf("got %q, want %q", got, "hello")
	}
}

func TestSetGetInt(t *testing.T) {
	cleanup := setupTestStorage(t)
	defer cleanup()

	if err := Set("counter", 42); err != nil {
		t.Fatalf("Set: %v", err)
	}

	got, err := Get[int]("counter")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}

	if got != 42 {
		t.Errorf("got %d, want 42", got)
	}
}

func TestSetGetStruct(t *testing.T) {
	cleanup := setupTestStorage(t)
	defer cleanup()

	type payload struct {
		Name  string
		Score int
	}

	want := payload{Name: "Alice", Score: 99}
	if err := Set("user", want); err != nil {
		t.Fatalf("Set: %v", err)
	}

	got, err := Get[payload]("user")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}

	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestSetOverwritesExistingValue(t *testing.T) {
	cleanup := setupTestStorage(t)
	defer cleanup()

	_ = Set("key", "first")
	_ = Set("key", "second")

	got, err := Get[string]("key")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}

	if got != "second" {
		t.Errorf("got %q, want %q", got, "second")
	}
}

func TestSetRemovesExistingExpirationDate(t *testing.T) {
	cleanup := setupTestStorage(t)
	defer cleanup()

	_ = SetWithExpiration("key", "temp", 50*time.Millisecond)
	_ = Set("key", "permanent")

	time.Sleep(100 * time.Millisecond)

	got, err := Get[string]("key")
	if err != nil {
		t.Fatalf("expected permanent value, got error: %v", err)
	}

	if got != "permanent" {
		t.Errorf("got %q, want %q", got, "permanent")
	}
}

func TestGetWithoutSetupReturnsError(t *testing.T) {
	storagePath = ""

	_, err := Get[string]("anything")
	if err == nil {
		t.Error("expected error when storage not set up, got nil")
	}
}

func TestSetWithoutSetupReturnsError(t *testing.T) {
	storagePath = ""

	if err := Set("anything", "value"); err == nil {
		t.Error("expected error when storage not set up, got nil")
	}
}

func TestHasReturnsTrueForExistingKey(t *testing.T) {
	cleanup := setupTestStorage(t)
	defer cleanup()

	_ = Set("present", true)
	if !Has("present") {
		t.Error("Has returned false for a key that was just Set")
	}
}

func TestHasReturnsFalseForMissingKey(t *testing.T) {
	cleanup := setupTestStorage(t)
	defer cleanup()

	if Has("ghost") {
		t.Error("Has returned true for a key that was never set")
	}
}

func TestHasReturnsFalseWithoutSetup(t *testing.T) {
	storagePath = ""

	if Has("anything") {
		t.Error("Has should return false when storage is not set up")
	}
}

func TestRemoveDeletesKey(t *testing.T) {
	cleanup := setupTestStorage(t)
	defer cleanup()

	_ = Set("temp", "data")
	if err := Remove("temp"); err != nil {
		t.Fatalf("Remove: %v", err)
	}

	if Has("temp") {
		t.Error("Has returned true after Remove")
	}
}

func TestRemoveNonExistentKeyIsNoOp(t *testing.T) {
	cleanup := setupTestStorage(t)
	defer cleanup()

	if err := Remove("nonexistent"); err != nil {
		t.Errorf("Remove on missing key returned error: %v", err)
	}
}

func TestRemoveWithoutSetupIsNoOp(t *testing.T) {
	storagePath = ""

	if err := Remove("anything"); err != nil {
		t.Errorf("Remove without setup returned error: %v", err)
	}
}

func TestRemoveAlsoDeletesExpirationFile(t *testing.T) {
	cleanup := setupTestStorage(t)
	defer cleanup()

	_ = SetWithExpiration("expiring", "value", time.Hour)

	epBefore := expirationPath("expiring")
	if _, err := os.Stat(epBefore); os.IsNotExist(err) {
		t.Fatal("expiration file was not created by SetWithExpiration")
	}

	_ = Remove("expiring")

	if bits.PathExists(epBefore) {
		t.Error("expiration file still exists after Remove")
	}
}

func TestSetWithExpirationValueAccessibleBeforeExpiry(t *testing.T) {
	cleanup := setupTestStorage(t)
	defer cleanup()

	_ = SetWithExpiration("short", "alive", time.Hour)

	got, err := Get[string]("short")
	if err != nil {
		t.Fatalf("Get before expiry: %v", err)
	}

	if got != "alive" {
		t.Errorf("got %q, want %q", got, "alive")
	}
}

func TestSetWithExpirationValueExpires(t *testing.T) {
	cleanup := setupTestStorage(t)
	defer cleanup()

	_ = SetWithExpiration("fleeting", "bye", 50*time.Millisecond)
	time.Sleep(100 * time.Millisecond)

	_, err := Get[string]("fleeting")
	if err == nil {
		t.Error("expected error after expiry, got nil")
	}

	if Has("fleeting") {
		t.Error("Has returned true for an expired key")
	}
}

func TestSetWithExpirationWithoutSetupReturnsError(t *testing.T) {
	storagePath = ""

	if err := SetWithExpiration("k", "v", time.Minute); err == nil {
		t.Error("expected error when storage not set up, got nil")
	}
}

func TestItemPathIsDeterministic(t *testing.T) {
	cleanup := setupTestStorage(t)
	defer cleanup()

	p1 := itemPath("same-key")
	p2 := itemPath("same-key")

	if p1 != p2 {
		t.Errorf("itemPath not deterministic: %q vs %q", p1, p2)
	}
}

func TestItemPathDifferentKeysProduceDifferentPaths(t *testing.T) {
	cleanup := setupTestStorage(t)
	defer cleanup()

	p1 := itemPath("key-a")
	p2 := itemPath("key-b")

	if p1 == p2 {
		t.Error("different keys produced the same path (hash collision)")
	}
}

func TestSetTruncatesPreviousValue(t *testing.T) {
	cleanup := setupTestStorage(t)
	defer cleanup()

	for _, kv := range [][2]string{
		{"key", strings.Repeat("long value ", 100)},
		{"key", "short"},
		{"fresh", "short"},
	} {
		if err := Set(kv[0], kv[1]); err != nil {
			t.Fatalf("Set(%q): %v", kv[0], err)
		}
	}

	overwritten, err := os.Stat(itemPath("key"))
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}

	fresh, err := os.Stat(itemPath("fresh"))
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}

	if overwritten.Size() != fresh.Size() {
		t.Errorf("overwritten file is %d bytes, want %d", overwritten.Size(), fresh.Size())
	}
}
