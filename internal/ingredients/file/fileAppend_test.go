package file

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gogrlx/grlx/v2/internal/cook"
	"github.com/gogrlx/grlx/v2/internal/ingredients"
)

func TestAppend(t *testing.T) {
	tempDir := t.TempDir()
	existingFile := filepath.Join(tempDir, "there-is-a-file-here")
	os.Create(existingFile)
	sampleDir := filepath.Join(tempDir, "there-is-a-dir-here")
	os.Mkdir(sampleDir, 0o755)
	file := filepath.Join(sampleDir, "there-is-a-file-here")
	os.Create(file)
	fileReadOnly := filepath.Join(tempDir, "there-is-a-read-only-file-here")
	_, err := os.Create(fileReadOnly)
	if err != nil {
		t.Fatalf("failed to create read-only file %s: %v", fileReadOnly, err)
	}
	err = os.Chmod(fileReadOnly, 0o444)
	if err != nil {
		t.Fatalf("failed to chmod read-only file %s: %v", fileReadOnly, err)
	}

	fileWithContent := filepath.Join(tempDir, "there-is-a-file-with-content-here")
	f, err := os.Create(fileWithContent)
	if err != nil {
		t.Fatalf("failed to create file with content %s: %v", fileWithContent, err)
	}
	_, err = f.WriteString("test")
	if err != nil {
		t.Fatalf("failed to write to file: %v", err)
	}
	f.Close()

	fileWithoutContent := filepath.Join(tempDir, "there-is-a-file-without-content-here")
	_, err = os.Create(fileWithoutContent)
	if err != nil {
		t.Fatalf("failed to create file without content %s: %v", fileWithoutContent, err)
	}
	anotherFileWithoutContent := filepath.Join(tempDir, "there-is-another-file-without-content-here")
	if err := os.WriteFile(anotherFileWithoutContent, nil, 0o644); err != nil {
		t.Fatalf("failed to create file without content %s: %v", anotherFileWithoutContent, err)
	}

	fakePath := filepath.Join("/", "fakepath")

	tests := []struct {
		name     string
		params   map[string]interface{}
		expected cook.Result
		error    error
		test     bool
	}{
		{
			name: "IncorrectFilename",
			params: map[string]interface{}{
				"name": 1,
			},
			expected: cook.Result{
				Succeeded: false,
				Failed:    true,
				Notes:     []fmt.Stringer{},
			},
			error: ingredients.ErrMissingName,
		},
		{
			name: "AppendRoot",
			params: map[string]interface{}{
				"name": "/",
			},
			expected: cook.Result{
				Succeeded: false,
				Failed:    true,
				Notes:     []fmt.Stringer{},
			},
			error: ErrModifyRoot,
		},
		{
			name: "AppendFileInvalidPermissions",
			params: map[string]interface{}{
				"name": fileReadOnly,
				"text": "test",
			},
			expected: cook.Result{
				Succeeded: false,
				Failed:    true,
				Changed:   false,
				Notes:     []fmt.Stringer{cook.Snprintf("file %s does not contain all specified content", fileReadOnly)},
			},
			error: fmt.Errorf("failed to open %s for appending: open %s: permission denied", fileReadOnly, fileReadOnly),
		},
		{
			name:   "AppendFileWithContent",
			params: map[string]interface{}{"name": fileWithContent, "text": "test"},
			expected: cook.Result{
				Succeeded: true,
				Failed:    false,
				Changed:   false,
				Notes:     []fmt.Stringer{},
			},
			error: nil,
		},
		{
			name:   "AppendFileWithoutContent",
			params: map[string]interface{}{"name": anotherFileWithoutContent, "text": "test"},
			expected: cook.Result{
				Succeeded: true,
				Failed:    false,
				Changed:   false,
				Notes:     []fmt.Stringer{cook.Snprintf("file %s does not contain all specified content", anotherFileWithoutContent), cook.Snprintf("appended to %s", anotherFileWithoutContent)},
			},
			error: nil,
		},
		{
			name:   "AppendFileWithContentAfterAppend",
			params: map[string]interface{}{"name": anotherFileWithoutContent, "text": "test"},
			expected: cook.Result{
				Succeeded: true,
				Failed:    false,
				Changed:   false,
				Notes:     []fmt.Stringer{},
			},
			error: nil,
		},
		{
			name:   "AppendDirectory",
			params: map[string]interface{}{"name": fakePath},
			expected: cook.Result{
				Succeeded: false,
				Failed:    true,
				Changed:   false,
				Notes:     []fmt.Stringer{cook.Snprintf("failed to open %s", fakePath)},
			},
			// The trailing OS error text varies by platform ("permission
			// denied" on Linux, "read-only file system" on macOS), so only
			// the stable prefix is asserted.
			error: fmt.Errorf("failed to create %s: open %s:", fakePath, fakePath),
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			f := File{
				id:     "",
				method: "",
				params: test.params,
			}
			result, err := f.append(context.TODO(), test.test)
			if err != nil || test.error != nil {
				if (err == nil && test.error != nil) || (err != nil && test.error == nil) {
					t.Errorf("expected error `%v`, got `%v`", test.error, err)
				} else if !strings.HasPrefix(err.Error(), test.error.Error()) {
					t.Errorf("expected error with prefix %v, got %v", test.error, err)
				}
			}
			compareResults(t, result, test.expected)
		})
	}
}

func TestAppendWritesMissingContent(t *testing.T) {
	tempDir := t.TempDir()
	target := filepath.Join(tempDir, "target")
	if err := os.WriteFile(target, []byte("existing\n"), 0o644); err != nil {
		t.Fatalf("failed to seed target: %v", err)
	}

	f := File{
		id:     "append-missing-content",
		method: "append",
		params: map[string]interface{}{
			"name": target,
			"text": "new content",
		},
	}

	result, err := f.append(context.TODO(), false)
	if err != nil {
		t.Fatalf("append returned error: %v", err)
	}
	if !result.Succeeded || !result.Changed {
		t.Fatalf("expected successful change, got %+v", result)
	}

	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("failed to read target: %v", err)
	}
	if string(got) != "existing\nnew content\n" {
		t.Fatalf("unexpected content: %q", got)
	}
}

func TestAppendLongLines(t *testing.T) {
	longLine := strings.Repeat("x", 128*1024)
	for _, text := range []string{longLine, "before\n" + longLine + "\nafter\n", longLine + "\r\nafter\r\n"} {
		t.Run(fmt.Sprintf("bytes-%d", len(text)), func(t *testing.T) {
			name := filepath.Join(t.TempDir(), "append.txt")
			const original = "existing\n"
			if err := os.WriteFile(name, []byte(original), 0o600); err != nil {
				t.Fatal(err)
			}
			file := File{params: map[string]interface{}{"name": name, "text": text}}
			result, err := file.append(context.Background(), false)
			if err != nil || !result.Succeeded || !result.Changed || result.Failed {
				t.Fatalf("append = %+v, %v", result, err)
			}
			contents, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			want := original + strings.TrimSuffix(strings.ReplaceAll(text, "\r\n", "\n"), "\n") + "\n"
			if string(contents) != want {
				t.Fatalf("appended content differs: got %d bytes, want %d", len(contents), len(want))
			}
			result, err = file.append(context.Background(), false)
			if err != nil || !result.Succeeded || result.Changed || result.Failed {
				t.Fatalf("second append = %+v, %v", result, err)
			}
		})
	}
}

func TestAppendPreservesLineBoundary(t *testing.T) {
	for _, existing := range []string{"old", "old\r", "old\n", "old\r\n", ""} {
		t.Run(fmt.Sprintf("existing_%q", existing), func(t *testing.T) {
			name := filepath.Join(t.TempDir(), "file")
			if err := os.WriteFile(name, []byte(existing), 0o640); err != nil {
				t.Fatal(err)
			}
			file := File{params: map[string]interface{}{"name": name, "text": "new"}}
			result, err := file.append(context.Background(), true)
			if err != nil || !result.Succeeded || !result.Changed {
				t.Fatalf("dry run: result=%+v err=%v", result, err)
			}
			contents, err := os.ReadFile(name)
			if err != nil || string(contents) != existing {
				t.Fatalf("dry run changed content: %q, err=%v", contents, err)
			}
			result, err = file.append(context.Background(), false)
			if err != nil || !result.Succeeded || !result.Changed {
				t.Fatalf("append: result=%+v err=%v", result, err)
			}
			want := existing
			if want != "" && !strings.HasSuffix(want, "\n") {
				want += "\n"
			}
			want += "new\n"
			contents, err = os.ReadFile(name)
			if err != nil || string(contents) != want {
				t.Fatalf("contents=%q, want=%q, err=%v", contents, want, err)
			}
			result, err = file.append(context.Background(), false)
			if err != nil || !result.Succeeded || result.Changed {
				t.Fatalf("second append: result=%+v err=%v", result, err)
			}
			info, err := os.Stat(name)
			if err != nil || info.Mode().Perm() != 0o640 {
				t.Fatalf("file permissions changed: info=%v err=%v", info, err)
			}
		})
	}
}
