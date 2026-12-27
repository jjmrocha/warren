package session

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/jjmrocha/ai-toolkit/llm"
)

func export(src Source, msgs []llm.Message, exported time.Time) error {
	info := src.ModelInfo()
	session := file{
		Session:  src.SessionID(),
		Exported: exported.UTC().Truncate(time.Second),
		Provider: string(info.Provider),
		Model:    info.Name,
		Effort:   string(src.Effort()),
		Messages: toMessages(msgs),
	}

	return writeJSON(DirName, session.Session, &session)
}

func writeJSON(dir, name string, content any) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	out, err := os.CreateTemp(dir, name+".*.tmp")
	if err != nil {
		return err
	}

	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)

	err = errors.Join(encoder.Encode(content), out.Close())
	if err == nil {
		err = os.Rename(out.Name(), filepath.Join(dir, name+".json"))
	}

	if err != nil {
		_ = os.Remove(out.Name())
	}

	return err
}
