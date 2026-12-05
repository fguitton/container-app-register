// Copyright (c) Privasys. All rights reserved.
// Licensed under the GNU Affero General Public License v3.0. See LICENSE.

package api

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Privasys/container-app-register/internal/model"
)

var sha256Hex = regexp.MustCompile(`^[0-9a-f]{64}$`)

// MaxDocument bounds one uploaded document.
const MaxDocument = 25 << 20

// uploadDocument keeps a document on the sealed volume, named by its
// SHA-256, and answers with the digest. The document itself never enters
// the ledger, which would grow with every file: a proposal records only the
// digest, which proves the document unchanged. The same document uploaded
// twice is kept once, and each upload is noted beside it (see
// recordUpload).
func (s *Server) uploadDocument(req *request) (any, error) {
	if s.Documents == "" {
		return nil, errors.New("this register keeps no documents")
	}
	if req.p == nil {
		return nil, errors.New("a document is uploaded by a member of the register")
	}
	if err := os.MkdirAll(s.Documents, 0o700); err != nil {
		return nil, err
	}
	tmp, err := os.CreateTemp(s.Documents, "upload-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())
	hash := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, hash), io.LimitReader(req.r.Body, MaxDocument+1))
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return nil, err
	}
	if n > MaxDocument {
		return nil, fmt.Errorf("a document is at most %d MiB", MaxDocument>>20)
	}
	if n == 0 {
		return nil, errors.New("the document is empty")
	}
	digest := hex.EncodeToString(hash.Sum(nil))
	final := filepath.Join(s.Documents, digest)
	if _, err := os.Stat(final); errors.Is(err, os.ErrNotExist) {
		if err := os.Rename(tmp.Name(), final); err != nil {
			return nil, err
		}
	}
	if err := s.recordUpload(req, digest, n); err != nil {
		return nil, err
	}
	return map[string]any{"digest": digest, "algorithm": "SHA-256", "size": n}, nil
}

// written says a handler has written its own response.
type written struct{}

// downloadDocument hands back a document the caller may read: one whose
// digest a proposal they decide, are party to or (when the pack says so)
// read the record of names in its evidence. Any other answers as an
// unknown document does. The register keeps
// no file name or type, so the type is detected and the name is the
// evidence's own (dedication_instrument.pdf, for instance).
func (s *Server) downloadDocument(req *request) (any, error) {
	digest := req.r.PathValue("digest")
	if !sha256Hex.MatchString(digest) {
		return nil, errors.New("a document is named by its SHA-256 digest")
	}
	taskID := req.r.URL.Query().Get("task")
	if taskID == "" {
		return nil, errors.New("name the proposal the document belongs to")
	}
	task, err := req.reg.EvidenceTask(req.p, taskID)
	if err != nil {
		if strings.HasPrefix(err.Error(), "no proposal") {
			return nil, fmt.Errorf("no document %s in proposal %s", digest, taskID)
		}
		return nil, err
	}
	name := ""
	for key, v := range task.Evidence {
		if d, _ := v.(string); d == digest {
			name = key
		}
	}
	if name == "" || s.Documents == "" {
		return nil, fmt.Errorf("no document %s in proposal %s", digest, taskID)
	}
	f, err := os.Open(filepath.Join(s.Documents, digest))
	if err != nil {
		return nil, fmt.Errorf("no document %s in proposal %s", digest, taskID)
	}
	defer f.Close()
	head := make([]byte, 512)
	n, _ := io.ReadFull(f, head)
	kind := http.DetectContentType(head[:n])
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	ext := ""
	switch {
	case strings.HasPrefix(kind, "application/pdf"):
		ext = ".pdf"
	case strings.HasPrefix(kind, "text/plain"):
		ext = ".txt"
	}
	h := req.w.Header()
	h.Set("Content-Type", kind)
	h.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s%s"`, name, ext))
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "private, no-store")
	req.w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(req.w, f)
	return written{}, nil
}

// An upload, as noted beside the document it brought: who uploaded it, in
// which tenant, for which organisations, and when. It stays on the sealed
// volume with the document and never enters the ledger.
type upload struct {
	Tenant        string   `json:"tenant"`
	Sub           string   `json:"sub"`
	Organisations []string `json:"organisations,omitempty"`
	At            int64    `json:"at"`
	Size          int64    `json:"size"`
}

// uploadsSuffix names the file of uploads beside a document. A document's
// own name is its digest alone, so this file is never served.
const uploadsSuffix = ".uploads"

var uploadsMu sync.Mutex

// recordUpload notes an upload beside its document, one JSON line each.
func (s *Server) recordUpload(req *request, digest string, size int64) error {
	affs, err := req.reg.Affiliations(req.p.Tenant, req.p.Sub)
	if err != nil {
		return err
	}
	u := upload{Tenant: req.p.Tenant, Sub: req.p.Sub, At: time.Now().Unix(), Size: size}
	for _, a := range affs {
		u.Organisations = append(u.Organisations, a.Organisation)
	}
	line, err := json.Marshal(u)
	if err != nil {
		return err
	}
	uploadsMu.Lock()
	defer uploadsMu.Unlock()
	f, err := os.OpenFile(filepath.Join(s.Documents, digest+uploadsSuffix), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(append(line, '\n')); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// uploadsOf reads the uploads noted beside a document; none for one
// uploaded before they were.
func (s *Server) uploadsOf(digest string) ([]upload, error) {
	f, err := os.Open(filepath.Join(s.Documents, digest+uploadsSuffix))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []upload
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var u upload
		if json.Unmarshal(sc.Bytes(), &u) == nil {
			out = append(out, u)
		}
	}
	return out, sc.Err()
}

// checkEvidence refuses a proposal naming a document its proposer may not
// name: one neither they nor an organisation of theirs uploaded, and that
// no proposal they may read (or whose record they read) already names. The
// refusal does not say whether the document exists. A register that keeps
// no documents records digests as before.
func (s *Server) checkEvidence(req *request, evidence map[string]string) error {
	if s.Documents == "" || len(evidence) == 0 {
		return nil
	}
	affs, err := req.reg.Affiliations(req.p.Tenant, req.p.Sub)
	if err != nil {
		return err
	}
	mine := map[string]bool{}
	for _, a := range affs {
		mine[a.Organisation] = true
	}
	keys := make([]string, 0, len(evidence))
	for key := range evidence {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	for _, key := range keys {
		digest := evidence[key]
		if !sha256Hex.MatchString(digest) {
			continue // the register refuses it, with its own message
		}
		ok, err := s.mayName(req, digest, mine)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("evidence %q may not name document %s: upload it first", key, digest)
		}
	}
	return nil
}

func (s *Server) mayName(req *request, digest string, mine map[string]bool) (bool, error) {
	ups, err := s.uploadsOf(digest)
	if err != nil {
		return false, err
	}
	for _, u := range ups {
		if u.Tenant != req.p.Tenant {
			continue
		}
		if u.Sub == req.p.Sub {
			return true, nil
		}
		for _, org := range u.Organisations {
			if mine[org] {
				return true, nil
			}
		}
	}
	return req.reg.NamesReadableEvidence(req.p, digest)
}

// taskDocument is one document a proposal names: its evidence key and
// digest, its size when the register keeps it, and who first uploaded it.
type taskDocument struct {
	Key        string    `json:"key"`
	Digest     string    `json:"digest"`
	Size       int64     `json:"size,omitempty"`
	ProvidedAt int64     `json:"provided_at,omitempty"`
	ProvidedBy *provider `json:"provided_by,omitempty"`
}

// provider is who uploaded a document: a subject and the organisations they
// belonged to, and their name for a role shown who acted.
type provider struct {
	Sub           string   `json:"sub"`
	Organisations []string `json:"organisations,omitempty"`
	Name          string   `json:"name,omitempty"`
}

// taskDocuments lists the documents a proposal names, in key order. Who
// provided one is the first upload noted in the tenant; a document
// uploaded before uploads were noted names no one.
func (s *Server) taskDocuments(req *request, task *model.Task) ([]taskDocument, error) {
	if len(task.Evidence) == 0 {
		return nil, nil
	}
	keys := make([]string, 0, len(task.Evidence))
	for key := range task.Evidence {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	var out []taskDocument
	var subs []string
	for _, key := range keys {
		digest, _ := task.Evidence[key].(string)
		if !sha256Hex.MatchString(digest) {
			continue
		}
		d := taskDocument{Key: key, Digest: digest}
		if s.Documents != "" {
			if info, err := os.Stat(filepath.Join(s.Documents, digest)); err == nil {
				d.Size = info.Size()
			}
			ups, err := s.uploadsOf(digest)
			if err != nil {
				return nil, err
			}
			for _, u := range ups {
				if u.Tenant == req.p.Tenant {
					d.ProvidedAt = u.At
					d.ProvidedBy = &provider{Sub: u.Sub, Organisations: u.Organisations}
					subs = append(subs, u.Sub)
					break
				}
			}
		}
		out = append(out, d)
	}
	if len(subs) > 0 && req.reg.SeesActors(req.p) {
		names, err := req.reg.DisplayNames(subs...)
		if err != nil {
			return nil, err
		}
		for _, d := range out {
			if d.ProvidedBy != nil {
				d.ProvidedBy.Name = names[d.ProvidedBy.Sub]
			}
		}
	}
	return out, nil
}
