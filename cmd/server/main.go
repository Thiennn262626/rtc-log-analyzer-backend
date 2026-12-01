package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"
	"webrtc-log-analyzer/internal/config"
	"webrtc-log-analyzer/internal/core/analyzer"
	"webrtc-log-analyzer/pkg/s3"
)

func main() {
	cfg := config.LoadConfig()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	s3client, err := s3.NewS3Service(s3.Config{
		S3Endpoint:  cfg.S3Endpoint,
		S3AccessKey: cfg.S3AccessKey,
		S3SecretKey: cfg.S3SecretKey,
		S3UseSSL:    cfg.S3UseSSL,
	})
	if err != nil {
		log.Fatalf("failed to connect S3: %v\n", err)
	}

	bucketName := cfg.S3BucketName
	objName := "log-test/a.log"
	if len(os.Args) > 1 && os.Args[1] != "" {
		objName = os.Args[1]
	}

	isBucketExists, err := s3client.CheckBucketExists(ctx, bucketName)
	if err != nil {
		log.Fatalf("failed to check bucket %s: %v\n", bucketName, err)
	}
	if !isBucketExists {
		log.Fatalf("failed to find bucket %s\n", bucketName)
	}

	object, err := s3client.GetObjectStream(ctx, bucketName, objName)
	if err != nil {
		log.Fatalf("failed to get object: %v\n", err)
	}
	defer object.Close()

	p := analyzer.NewStreamParser()
	metrics, err := p.ParseStream(ctx, object)
	if err != nil {
		log.Fatalf("failed to parse stream: %v\n", err)
	}

	fmt.Printf("\n--- Timeline theo phút (%s, %d phút) ---\n", objName, len(metrics))
	for _, m := range metrics {
		pcShort := m.PCID
		if len(pcShort) > 8 {
			pcShort = pcShort[:8]
		}
		fmt.Printf("  %s | PC:%s | Pkts(R:%6d S:%5d L:%3d) | Loss:%5.2f%% | Kbps(In:%5.1f Out:%5.1f) | RTT:%6.1fms | Jitter:%5.2fms | JBD:%5.2fms | Conceal:%5.2f%% | AudioLvl:%.5f | MOS:%.2f | Score:%5.1f\n",
			m.MinuteTime.UTC().Format("15:04"), pcShort,
			m.PacketsReceived, m.PacketsSent, m.PacketsLost, m.PacketLossRate,
			m.InboundBitrateKbps, m.OutboundBitrateKbps,
			m.RTTms, m.JitterMs, m.JitterBufferDelayMs,
			m.ActiveConcealmentRatePct, m.AudioLevel, m.MOS, m.AverageScore)
	}
}
