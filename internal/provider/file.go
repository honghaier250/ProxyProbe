package provider

import (
	"bufio"
	"context"
	"os"
	"regexp"
	"strconv"

	"github.com/honghaier/proxyprobe/pkg/models"
)

// FileProvider reads targets from a previous results file.
type FileProvider struct {
	filePath string
}

func NewFileProvider(path string) *FileProvider {
	return &FileProvider{filePath: path}
}

func (f *FileProvider) Name() string {
	return "FileProvider"
}

func (f *FileProvider) Fetch(ctx context.Context, out chan<- models.Target, errs chan<- error) {
	file, err := os.Open(f.filePath)
	if os.IsNotExist(err) {
		return
	}
	if err != nil {
		if errs != nil {
			errs <- err
		}
		return
	}
	defer file.Close()

	// Pattern: [protocol] ip:port
	re := regexp.MustCompile(`\[(\w+)\]\s+([\d\.]+):(\d+)`)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return
		default:
			line := scanner.Text()
			matches := re.FindStringSubmatch(line)
			if len(matches) == 4 {
				proto := matches[1]
				ip := matches[2]
				port, _ := strconv.Atoi(matches[3])
				out <- models.Target{
					IP:           ip,
					Port:         port,
					ProtocolHint: proto,
				}
			}
		}
	}
}
