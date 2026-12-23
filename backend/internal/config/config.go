package config

import (
	"fmt"
	"github.com/spf13/viper"
	"strings"
)

type Config struct {
	Addr, DatabaseURL, UploadDir, AssetDir, RedisAddr, RedisPassword string
	S3Endpoint, S3AccessKey, S3SecretKey, S3Bucket                   string
	S3Secure, Secure, Seed, Gateway                                  bool
}

func Load() (Config, error) {
	v := viper.New()
	v.AutomaticEnv()
	v.SetDefault("LISTEN_ADDR", "127.0.0.1:8711")
	v.SetDefault("REDIS_ADDR", "127.0.0.1:56379")
	v.SetDefault("UPLOAD_DIR", "data")
	v.SetDefault("ASSET_DIR", "../frontend/public/art")
	v.SetDefault("SEED_DEMO", true)
	v.SetDefault("S3_SECURE", true)
	get := v.GetString
	cfg := Config{Addr: get("LISTEN_ADDR"), DatabaseURL: get("DATABASE_URL"), RedisAddr: get("REDIS_ADDR"), RedisPassword: get("REDIS_PASSWORD"),
		UploadDir: get("UPLOAD_DIR"), AssetDir: get("ASSET_DIR"), Seed: v.GetBool("SEED_DEMO"), Gateway: v.GetBool("BEHIND_GATEWAY"), Secure: v.GetBool("COOKIE_SECURE"),
		S3Endpoint: get("S3_ENDPOINT"), S3Bucket: get("S3_BUCKET"), S3AccessKey: get("S3_ACCESS_KEY"), S3SecretKey: get("S3_SECRET_KEY"), S3Secure: v.GetBool("S3_SECURE")}
	if strings.TrimSpace(cfg.DatabaseURL) == "" {
		return cfg, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.S3Endpoint != "" && (cfg.S3Bucket == "" || cfg.S3AccessKey == "" || cfg.S3SecretKey == "") {
		return cfg, fmt.Errorf("incomplete S3 configuration")
	}
	return cfg, nil
}
