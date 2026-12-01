package main

import (
	"context"
	"log"
	"time"
	"webrtc-log-analyzer/internal/config"
	"webrtc-log-analyzer/internal/core/analyzer"
	"webrtc-log-analyzer/pkg/s3"
)

func main() {
	cfg := config.LoadConfig()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	s3client, err := s3.NewS3Service(s3.Config{
		S3Endpoint:  cfg.S3Endpoint,
		S3AccessKey: cfg.S3AccessKey,
		S3SecretKey: cfg.S3SecretKey,
		S3UseSSL:    cfg.S3UseSSL,
	})

	//
	bucketName := "rtc-log"

	//
	objName := "log-test/a.log"
	//objName := "log-test/log-05d451f2-5984-4c3c-a466-936d1c942610.log"
	//objName := "log-test/log-stats-logan.dev-logan.dev-24f85281-d942-450a-a62f-fd924eb0e0e4.log"

	if err != nil {
		log.Fatalf("failed to connect S3: %v\n", err)
	}
	isBucketExists, err := s3client.CheckBucketExists(ctx, bucketName)
	if err != nil {
		return
	}
	if isBucketExists {
		object, err := s3client.GetObjectStream(ctx, bucketName, objName)
		if err != nil {
			log.Fatalf("failed to get object: %v\n", err)
		}
		p := analyzer.NewStreamParser()

		err = p.ParseStream(ctx, object)

		if err != nil {
			log.Fatalf("failed to parse stream: %v\n", err)
		}
	} else {
		log.Fatalf("failed to find bucket %s\n", bucketName)
	}

}
