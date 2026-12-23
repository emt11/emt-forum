package task

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/emt11/emt-forum/backend/internal/config"
	"github.com/emt11/emt-forum/backend/internal/model"
	"github.com/emt11/emt-forum/backend/internal/storage"
	"github.com/hibiken/asynq"
	"gorm.io/gorm"
)

const Kind = "media:preview"

func Connection(cfg config.Config) asynq.RedisClientOpt {
	return asynq.RedisClientOpt{Addr: cfg.RedisAddr, Password: cfg.RedisPassword}
}
func Submit(c *asynq.Client, id string) error {
	_, e := c.Enqueue(asynq.NewTask(Kind, []byte(id)), asynq.Timeout(3*time.Minute), asynq.MaxRetry(2), asynq.Unique(time.Minute))
	if errors.Is(e, asynq.ErrDuplicateTask) {
		return nil
	}
	return e
}
func Transcode(m model.Media) bool {
	return m.Kind == "background" && (strings.HasPrefix(m.Mime, "video/") || m.Mime == "image/gif")
}

type Processor struct {
	DB    *gorm.DB
	Files *storage.Store
}

func (p Processor) ProcessTask(ctx context.Context, t *asynq.Task) error {
	var m model.Media
	db := p.DB.WithContext(ctx)
	if e := db.First(&m, "id = ?", string(t.Payload())).Error; e != nil {
		if errors.Is(e, gorm.ErrRecordNotFound) {
			return nil
		}
		return e
	}
	if m.Preview && m.State == "ready" {
		return nil
	}
	e := p.process(ctx, m)
	if e != nil {
		tries, _ := asynq.GetRetryCount(ctx)
		max, _ := asynq.GetMaxRetry(ctx)
		if tries >= max && Transcode(m) {
			db.Model(&m).Update("state", "failed")
		}
		return e
	}
	r := db.Model(&m).Updates(map[string]any{"state": "ready", "preview": true})
	if r.Error == nil && r.RowsAffected == 0 {
		p.Files.Remove(ctx, m.ID+".webp")
		p.Files.Remove(ctx, m.ID+".mp4")
	}
	return r.Error
}
func (p Processor) process(ctx context.Context, m model.Media) error {
	dir, e := os.MkdirTemp("", "emt-preview-*")
	if e != nil {
		return e
	}
	defer os.RemoveAll(dir)
	in, e := p.Files.Open(ctx, m.ID)
	if e != nil {
		return e
	}
	defer in.Close()
	f, e := os.Create(dir + "/input")
	if e != nil {
		return e
	}
	_, e = io.Copy(f, in)
	if ce := f.Close(); ce != nil {
		return ce
	}
	if e != nil {
		return e
	}
	run := func(bin string, args ...string) error {
		cmd := exec.CommandContext(ctx, bin, args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "VIPS_CONCURRENCY=2")
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%s: %w", bin, err)
		}
		return nil
	}
	put := func(name, suffix, mime string) error {
		out, err := os.Open(dir + "/" + name)
		if err != nil {
			return err
		}
		defer out.Close()
		stat, err := out.Stat()
		if err != nil {
			return err
		}
		return p.Files.Put(ctx, m.ID+suffix, out, stat.Size(), mime)
	}
	if Transcode(m) {
		args := []string{"-nostdin", "-loglevel", "error", "-protocol_whitelist", "file", "-f"}
		switch m.Mime {
		case "video/mp4":
			args = append(args, "mov")
		case "video/webm":
			args = append(args, "matroska")
		default:
			args = append(args, "gif")
		}
		args = append(args, "-threads", "2", "-i", "input", "-an", "-sn", "-t", "60", "-vf", "scale=1920:1080:force_original_aspect_ratio=decrease:force_divisible_by=2,fps=24", "-c:v", "libx264", "-crf", "23", "-threads", "2", "-pix_fmt", "yuv420p", "-preset", "veryfast", "-movflags", "+faststart", "loop.mp4")
		if e = run("ffmpeg", args...); e != nil {
			return e
		}
		if e = run("ffmpeg", "-nostdin", "-loglevel", "error", "-i", "loop.mp4", "-frames:v", "1", "poster.webp"); e != nil {
			return e
		}
		if e = put("loop.mp4", ".mp4", "video/mp4"); e != nil {
			return e
		}
	} else {
		size := "720x540"
		if m.Kind == "background" {
			size = "1920x1080"
		}
		if e = run("vipsthumbnail", "input", "--size", size, "-o", "poster.webp[Q=87]"); e != nil {
			return e
		}
	}
	return put("poster.webp", ".webp", "image/webp")
}
