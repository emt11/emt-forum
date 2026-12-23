// Package storage handles private, immutable media. Object keys are generated
// UUIDs, never file names or relative paths from an uploaded document.
package storage

import (
	"context"
	"errors"
	"github.com/emt11/emt-forum/backend/internal/config"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Store struct {
	dir    string
	bucket string
	client *minio.Client
}

func New(cfg config.Config) (*Store, error) {
	s := &Store{dir: cfg.UploadDir, bucket: cfg.S3Bucket}
	if cfg.S3Endpoint != "" {
		c, e := minio.New(cfg.S3Endpoint, &minio.Options{Creds: credentials.NewStaticV4(cfg.S3AccessKey, cfg.S3SecretKey, ""), Secure: cfg.S3Secure})
		if e != nil {
			return nil, e
		}
		s.client = c
	} else if e := os.MkdirAll(s.dir, 0700); e != nil {
		return nil, e
	}
	return s, nil
}
func valid(key string) bool {
	return key != "" && !strings.ContainsAny(key, "/\\") && !strings.HasPrefix(key, ".")
}
func (s *Store) Put(ctx context.Context, key string, r io.Reader, size int64, mime string) error {
	if !valid(key) {
		return errors.New("invalid media key")
	}
	if s.client != nil {
		_, e := s.client.PutObject(ctx, s.bucket, key, r, size, minio.PutObjectOptions{ContentType: mime})
		return e
	}
	f, e := os.CreateTemp(s.dir, ".upload-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	n, e := io.Copy(f, r)
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	if n != size {
		return io.ErrUnexpectedEOF
	}
	return os.Rename(f.Name(), filepath.Join(s.dir, key))
}
func (s *Store) Open(ctx context.Context, key string) (io.ReadSeekCloser, error) {
	if !valid(key) {
		return nil, errors.New("invalid media key")
	}
	if s.client != nil {
		obj, e := s.client.GetObject(ctx, s.bucket, key, minio.GetObjectOptions{})
		if e != nil {
			return nil, e
		}
		if _, e = obj.Stat(); e != nil {
			obj.Close()
			return nil, e
		}
		return obj, nil
	}
	return os.Open(filepath.Join(s.dir, key))
}
func (s *Store) Remove(ctx context.Context, key string) error {
	if !valid(key) {
		return errors.New("invalid media key")
	}
	if s.client != nil {
		return s.client.RemoveObject(ctx, s.bucket, key, minio.RemoveObjectOptions{})
	}
	e := os.Remove(filepath.Join(s.dir, key))
	if errors.Is(e, os.ErrNotExist) {
		return nil
	}
	return e
}
