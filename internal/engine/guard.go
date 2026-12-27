package engine

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/ai-toolkit/tools"
	"github.com/jjmrocha/warren/internal/config"
	"github.com/jjmrocha/warren/internal/session"
)

var fileWriters = []string{"file_write", "file_edit", "file_delete"}

var fileReaders = []string{"file_read", "file_list", "file_search", "file_workdir"}

var protectedPaths = []string{config.FileName, session.DirName}

func guardTools(checkCall tools.Interceptor) tools.Interceptor {
	return func(ctx context.Context, tool llm.Tool, call llm.ToolCall) error {
		if slices.Contains(fileWriters, call.Name) || slices.Contains(fileReaders, call.Name) {
			return guardFiles(ctx, tool, call)
		}

		return checkCall(ctx, tool, call)
	}
}

func guardFiles(_ context.Context, _ llm.Tool, call llm.ToolCall) error {
	if !slices.Contains(fileWriters, call.Name) {
		return nil
	}

	path, _ := call.Arguments["path"].(string)
	top, _, _ := strings.Cut(filepath.ToSlash(filepath.Clean(path)), "/")

	if slices.ContainsFunc(protectedPaths, func(protected string) bool { return strings.EqualFold(top, protected) }) {
		return fmt.Errorf("%w: %s", ErrProtectedPath, path)
	}

	return nil
}
