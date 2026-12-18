// SPDX-FileCopyrightText: 2026 FredericCJ
// SPDX-License-Identifier: MPL-2.0

package assessment

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/FredericCJ/go-defensive-coding-standard/v5/internal/checkio"
)

// Trust contains separately supplied public identities. It carries no
// credentials. The operator must verify reviewer independence separately.
type Trust struct {
	Owners             []string
	Reviewers, Runners map[string]string
}

// Policy validates independent, non-overlapping Ed25519 keys and returns the
// exact digest to bind into a review packet.
func Policy(path string) (Trust, string, error) {
	var trust Trust
	raw, err := checkio.Read(path)
	if err != nil {
		return trust, "", err
	}
	var doc object
	if err = checkio.Decode(raw, &doc); err != nil {
		return trust, "", err
	}
	if _, err = fields(doc, []string{"owners", "reviewers", "runners"}, nil); err != nil {
		return trust, "", err
	}
	trust.Owners, err = list(doc["owners"])
	if err != nil || len(trust.Owners) == 0 {
		return trust, "", errors.New("missing owner list")
	}
	for _, owner := range trust.Owners {
		if !account(owner) {
			return trust, "", errors.New("invalid owner")
		}
	}
	keys := make(map[string]bool)
	for role, dst := range map[string]*map[string]string{"reviewers": &trust.Reviewers, "runners": &trust.Runners} {
		row, ok := doc[role].(object)
		if !ok {
			return trust, "", fmt.Errorf("invalid %s", role)
		}
		*dst = make(map[string]string)
		for name, v := range row {
			key := text(v)
			body, found := strings.CutPrefix(key, "ssh-ed25519 ")
			if !account(name) || !found || len(body) != 68 {
				return trust, "", fmt.Errorf("invalid Ed25519 identity %q", name)
			}
			wire, decodeErr := base64.StdEncoding.Strict().DecodeString(body)
			if decodeErr != nil || len(wire) != 51 || !bytes.HasPrefix(wire, []byte("\x00\x00\x00\x0bssh-ed25519\x00\x00\x00\x20")) {
				return trust, "", errors.New("malformed Ed25519 public key")
			}
			if keys[key] {
				return trust, "", errors.New("invalid policy: Duplicate signing key")
			}
			keys[key] = true
			(*dst)[name] = key
		}
	}
	if len(trust.Reviewers) == 0 {
		return trust, "", errors.New("no trusted reviewer")
	}
	return trust, checkio.Sum(raw), nil
}

// Open through a directory handle so concurrent symlink substitution cannot
// escape the evidence tree. A FIFO cannot block the regular file check.
func contained(folder, name string) ([]byte, error) {
	if !filepath.IsLocal(name) {
		return nil, fmt.Errorf("unsafe evidence path %q", name)
	}
	root, err := os.OpenRoot(filepath.Clean(folder))
	if err != nil {
		return nil, err
	}
	file, err := root.OpenFile(name, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, errors.Join(err, root.Close())
	}
	data, err := checkio.ReadFile(file)
	return data, errors.Join(err, file.Close(), root.Close())
}

func artifact(folder string, row object) ([]byte, error) {
	name := text(row["file"])
	data, err := contained(folder, name)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || checkio.Sum(data) != text(row["sha256"]) {
		return nil, fmt.Errorf("missing or altered evidence %q", name)
	}
	return data, nil
}

// Snapshot binds a packet and all declared attachments before project code runs.
func Snapshot(folder string) (string, error) {
	raw, err := contained(folder, "evidence.json")
	if err != nil {
		return "", err
	}
	var doc object
	if err = checkio.Decode(raw, &doc); err != nil {
		return "", err
	}
	for _, name := range []string{"records", "workloads"} {
		rows, ok := doc[name].(object)
		if !ok {
			return "", fmt.Errorf("invalid %s", name)
		}
		for _, value := range rows {
			row, valid := value.(object)
			if !valid {
				return "", errors.New("invalid attachment record")
			}
			if _, err = artifact(folder, row); err != nil {
				return "", err
			}
		}
	}
	current, err := contained(folder, "evidence.json")
	if err != nil {
		return "", err
	}
	if !bytes.Equal(raw, current) {
		return "", errors.New("packet changed during read")
	}
	return checkio.Sum(raw), nil
}

func verify(ctx context.Context, folder, name string, data []byte, principal string, keys map[string]string, namespace string) (result error) {
	key, ok := keys[principal]
	if !account(principal) || !ok {
		return fmt.Errorf("signature policy: Untrusted %s identity %q", namespace, principal)
	}
	sig, err := contained(folder, name)
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "gdcs-signature-")
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, os.RemoveAll(dir)) }()
	allowed := filepath.Join(dir, "allowed")
	proof := filepath.Join(dir, "proof.sig")
	if err = os.WriteFile(allowed, []byte(principal+" "+key+"\n"), 0o600); err != nil {
		return err
	}
	if err = os.WriteFile(proof, sig, 0o600); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ssh-keygen")
	cmd.Args = append(cmd.Args, "-Y", "verify", "-f", allowed, "-I", principal, "-n", namespace, "-s", proof)
	cmd.Stdin = bytes.NewReader(data)
	cmd.WaitDelay = 5 * time.Second
	if err = cmd.Run(); err != nil {
		return fmt.Errorf("invalid %s signature for %s: %w", namespace, principal, err)
	}
	return nil
}
