package ownership

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type Record struct {
	OwnershipRef string `json:"ownership_ref"`
	State        string `json:"state"`
	PromptSHA256 string `json:"prompt_sha256"`
	OutputSHA256 string `json:"output_sha256,omitempty"`
	OutputBytes  int    `json:"output_bytes,omitempty"`
}

type Registry struct {
	path string
}

type registryFile struct {
	Records []Record `json:"records"`
}

var safeOwnershipRef = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)
var sha256Hex = regexp.MustCompile(`^[a-f0-9]{64}$`)

func NewRegistry(path string) *Registry {
	return &Registry{path: path}
}

func (r *Registry) Prepare(ownershipRef, promptSHA256 string) error {
	if !safeOwnershipRef.MatchString(ownershipRef) {
		return fmt.Errorf("invalid_ownership_ref")
	}
	if !sha256Hex.MatchString(promptSHA256) {
		return fmt.Errorf("invalid_prompt_sha256")
	}
	file, err := r.read()
	if err != nil {
		return err
	}
	for _, record := range file.Records {
		if record.OwnershipRef == ownershipRef {
			return fmt.Errorf("ownership_ref_exists")
		}
	}
	file.Records = append(file.Records, Record{
		OwnershipRef: ownershipRef,
		State:        "prepared",
		PromptSHA256: promptSHA256,
	})
	return r.write(file)
}

func (r *Registry) Complete(ownershipRef, outputSHA256 string, outputBytes int) error {
	if !sha256Hex.MatchString(outputSHA256) || outputBytes < 0 {
		return fmt.Errorf("invalid_output_metadata")
	}
	file, err := r.read()
	if err != nil {
		return err
	}
	for i := range file.Records {
		if file.Records[i].OwnershipRef != ownershipRef {
			continue
		}
		if file.Records[i].State != "prepared" {
			return fmt.Errorf("ownership_ref_not_prepared")
		}
		file.Records[i].State = "completed"
		file.Records[i].OutputSHA256 = outputSHA256
		file.Records[i].OutputBytes = outputBytes
		return r.write(file)
	}
	return fmt.Errorf("ownership_ref_not_found")
}

func (r *Registry) Find(ownershipRef string) (Record, error) {
	file, err := r.read()
	if err != nil {
		return Record{}, err
	}
	for _, record := range file.Records {
		if record.OwnershipRef == ownershipRef {
			return record, nil
		}
	}
	return Record{}, fmt.Errorf("ownership_ref_not_found")
}

func (r *Registry) read() (registryFile, error) {
	var file registryFile
	bytes, err := os.ReadFile(r.path)
	if os.IsNotExist(err) {
		return file, nil
	}
	if err != nil {
		return file, fmt.Errorf("read registry: %w", err)
	}
	if err := json.Unmarshal(bytes, &file); err != nil {
		return file, fmt.Errorf("parse registry: %w", err)
	}
	return file, nil
}

func (r *Registry) write(file registryFile) error {
	if strings.TrimSpace(r.path) == "" {
		return fmt.Errorf("registry path is required")
	}
	if err := os.MkdirAll(filepath.Dir(r.path), 0o700); err != nil {
		return fmt.Errorf("create registry directory: %w", err)
	}
	bytes, err := json.Marshal(file)
	if err != nil {
		return fmt.Errorf("encode registry: %w", err)
	}
	if err := os.WriteFile(r.path, append(bytes, '\n'), 0o600); err != nil {
		return fmt.Errorf("write registry: %w", err)
	}
	return nil
}
