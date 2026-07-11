package collector

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"

	"logger-manager/internal/config"
	"logger-manager/internal/models"
	"logger-manager/internal/repository"
)

// Collector gathers logs from registered microservices.
type Collector struct {
	cfg          config.CollectorConfig
	registryRepo *repository.ServiceRegistryRepository
	jobRepo      *repository.CollectionJobRepository
	httpClient   *http.Client
}

// NewCollector creates a new log collector.
func NewCollector(
	cfg config.CollectorConfig,
	registryRepo *repository.ServiceRegistryRepository,
	jobRepo *repository.CollectionJobRepository,
) *Collector {
	_ = os.MkdirAll(cfg.OutputDir, 0750)
	_ = os.MkdirAll(cfg.TempDir, 0750)

	return &Collector{
		cfg:          cfg,
		registryRepo: registryRepo,
		jobRepo:      jobRepo,
		httpClient: &http.Client{
			Timeout: cfg.TimeoutPerSvc,
		},
	}
}

// StartJob creates and runs a log collection job.
func (c *Collector) StartJob(ctx context.Context, req models.CreateCollectionJobRequest) (*models.CollectionJob, error) {
	now := time.Now().UTC()
	jobID := uuid.New().String()
	outputName := fmt.Sprintf("logcollect_%s_%s", now.Format("20060102_150405"), jobID[:8])

	job := &models.CollectionJob{
		ID:             jobID,
		Status:         "pending",
		Services:       req.Services,
		CompressOutput: req.CompressOutput,
		CreatedAt:      now,
	}

	// Parse time filters.
	if req.IncludeFrom != "" {
		if t, err := time.Parse(time.RFC3339, req.IncludeFrom); err == nil {
			job.IncludeFrom = t
		}
	}
	if req.IncludeTo != "" {
		if t, err := time.Parse(time.RFC3339, req.IncludeTo); err == nil {
			job.IncludeTo = t
		}
	}

	if req.CompressOutput {
		job.OutputPath = filepath.Join(c.cfg.OutputDir, outputName+".tar.gz")
	} else {
		job.OutputPath = filepath.Join(c.cfg.OutputDir, outputName)
	}

	if err := c.jobRepo.Create(ctx, job); err != nil {
		return nil, fmt.Errorf("create collection job: %w", err)
	}

	// Run collection async.
	go c.runJob(context.Background(), job)

	return job, nil
}

// GetJob returns a collection job by ID.
func (c *Collector) GetJob(ctx context.Context, id string) (*models.CollectionJob, error) {
	return c.jobRepo.GetByID(ctx, id)
}

// ListJobs returns recent collection jobs.
func (c *Collector) ListJobs(ctx context.Context, limit int) ([]models.CollectionJob, error) {
	if limit <= 0 {
		limit = 20
	}
	return c.jobRepo.List(ctx, limit)
}

func (c *Collector) runJob(ctx context.Context, job *models.CollectionJob) {
	_ = c.jobRepo.UpdateStatus(ctx, job.ID, "running", "", 0)
	log.Printf("starting log collection job %s", job.ID)

	// Determine which services to collect from.
	services, err := c.resolveServices(ctx, job.Services)
	if err != nil {
		_ = c.jobRepo.UpdateStatus(ctx, job.ID, "failed", err.Error(), 0)
		return
	}

	// Create temp directory for this job.
	tempDir := filepath.Join(c.cfg.TempDir, job.ID)
	if err := os.MkdirAll(tempDir, 0750); err != nil {
		_ = c.jobRepo.UpdateStatus(ctx, job.ID, "failed", err.Error(), 0)
		return
	}
	defer os.RemoveAll(tempDir)

	// Collect from each service concurrently.
	var wg sync.WaitGroup
	sem := make(chan struct{}, c.cfg.MaxConcurrent)
	mu := &sync.Mutex{}
	var totalSize int64
	var collectionErrors []string

	for _, svc := range services {
		wg.Add(1)
		go func(svc models.ServiceInfo) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			size, err := c.collectFromService(ctx, svc, tempDir)
			mu.Lock()
			defer mu.Unlock()
			totalSize += size
			if err != nil {
				collectionErrors = append(collectionErrors, fmt.Sprintf("%s: %v", svc.Name, err))
				log.Printf("collection from %s failed: %v", svc.Name, err)
			} else {
				log.Printf("collected %d bytes from %s", size, svc.Name)
			}
		}(svc)
	}

	wg.Wait()

	// Package the collected logs.
	if job.CompressOutput {
		if err := c.compressDir(tempDir, job.OutputPath); err != nil {
			errMsg := fmt.Sprintf("compress failed: %v", err)
			_ = c.jobRepo.UpdateStatus(ctx, job.ID, "failed", errMsg, totalSize)
			return
		}
	} else {
		if err := os.Rename(tempDir, job.OutputPath); err != nil {
			// Fallback: copy instead of rename.
			_ = copyDir(tempDir, job.OutputPath)
		}
	}

	status := "completed"
	errMsg := ""
	if len(collectionErrors) > 0 {
		status = "completed_with_errors"
		errMsg = fmt.Sprintf("%d errors: %v", len(collectionErrors), collectionErrors)
	}

	_ = c.jobRepo.UpdateStatus(ctx, job.ID, status, errMsg, totalSize)
	log.Printf("collection job %s finished: %s (%d bytes)", job.ID, status, totalSize)
}

func (c *Collector) resolveServices(ctx context.Context, requested []string) ([]models.ServiceInfo, error) {
	if len(requested) == 0 {
		// Collect from all online services.
		return c.registryRepo.ListOnline(ctx)
	}

	var result []models.ServiceInfo
	for _, name := range requested {
		svc, err := c.registryRepo.GetByName(ctx, name)
		if err != nil {
			log.Printf("service %s not found in registry, skipping", name)
			continue
		}
		result = append(result, *svc)
	}

	if len(result) == 0 {
		return nil, fmt.Errorf("no valid services found for collection")
	}
	return result, nil
}

func (c *Collector) collectFromService(ctx context.Context, svc models.ServiceInfo, destDir string) (int64, error) {
	svcDir := filepath.Join(destDir, svc.Name)
	if err := os.MkdirAll(svcDir, 0750); err != nil {
		return 0, err
	}

	var totalSize int64

	// Try to fetch logs via the service's log API endpoint.
	logURL := fmt.Sprintf("http://%s:%d/api/v1/logs/export", svc.Host, svc.Port)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, logURL, nil)
	if err != nil {
		return 0, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		// If HTTP fails, try collecting from known log file paths.
		return c.collectFromPaths(svc, svcDir)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.collectFromPaths(svc, svcDir)
	}

	outFile := filepath.Join(svcDir, svc.Name+".log")
	f, err := os.Create(outFile)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	n, err := io.Copy(f, io.LimitReader(resp.Body, 500<<20)) // 500MB limit per service
	return n + totalSize, err
}

func (c *Collector) collectFromPaths(svc models.ServiceInfo, destDir string) (int64, error) {
	var totalSize int64

	for _, logPath := range svc.LogPaths {
		matches, err := filepath.Glob(logPath)
		if err != nil {
			continue
		}

		for _, match := range matches {
			info, err := os.Stat(match)
			if err != nil || info.IsDir() {
				continue
			}

			src, err := os.Open(match)
			if err != nil {
				continue
			}

			destFile := filepath.Join(destDir, filepath.Base(match))
			dst, err := os.Create(destFile)
			if err != nil {
				src.Close()
				continue
			}

			n, _ := io.Copy(dst, src)
			totalSize += n

			src.Close()
			dst.Close()
		}
	}

	return totalSize, nil
}

func (c *Collector) compressDir(srcDir, destPath string) error {
	outFile, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	gzWriter := gzip.NewWriter(outFile)
	defer gzWriter.Close()

	tw := tar.NewWriter(gzWriter)
	defer tw.Close()

	return filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}

		header, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		header.Name = relPath

		if err := tw.WriteHeader(header); err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()

		_, err = io.Copy(tw, f)
		return err
	})
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		destPath := filepath.Join(dst, relPath)

		if info.IsDir() {
			return os.MkdirAll(destPath, info.Mode())
		}

		srcFile, err := os.Open(path)
		if err != nil {
			return err
		}
		defer srcFile.Close()

		if err := os.MkdirAll(filepath.Dir(destPath), 0750); err != nil {
			return err
		}

		dstFile, err := os.Create(destPath)
		if err != nil {
			return err
		}
		defer dstFile.Close()

		_, err = io.Copy(dstFile, srcFile)
		return err
	})
}

// CleanupOldCollections removes collection outputs older than retention days.
func (c *Collector) CleanupOldCollections() {
	cutoff := time.Now().AddDate(0, 0, -c.cfg.RetentionDays)

	entries, err := os.ReadDir(c.cfg.OutputDir)
	if err != nil {
		return
	}

	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if info.ModTime().Before(cutoff) {
			path := filepath.Join(c.cfg.OutputDir, entry.Name())
			if entry.IsDir() {
				_ = os.RemoveAll(path)
			} else {
				_ = os.Remove(path)
			}
			log.Printf("cleaned up old collection: %s", entry.Name())
		}
	}
}
