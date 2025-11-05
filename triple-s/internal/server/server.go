package server

import (
	"encoding/csv"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"triple-s/internal/utils"
)

type Server struct {
	baseDir string
}

func New(baseDir string) *Server {
	return &Server{baseDir: baseDir}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(r.URL.Path, "/")
	parts := strings.SplitN(path, "/", 2)

	if err := s.InitBucketMetadata(); err != nil {
		log.Fatal("Failed to initialize bucket metadata:", err)
	}

	switch r.Method {
	case http.MethodGet:
		if path == "" {
			s.ListBuckets(w)
		} else if len(parts) == 1 {
			s.ListObjectsInBucket(w, parts[0])
		} else if len(parts) == 2 {
			s.GetObject(w, r, parts[0], parts[1])
		} else {
			utils.WriteErrorXML(w, "Not Found", http.StatusNotFound)
		}
	case http.MethodPut:
		if len(parts) == 1 {
			s.CreateBucket(w, r, parts[0])
		} else if len(parts) == 2 {
			s.PutObject(w, r, parts[0], parts[1])
		} else {
			utils.WriteErrorXML(w, "Bad Request", http.StatusBadRequest)
		}
	case http.MethodDelete:
		if len(parts) == 1 {
			s.DeleteBucket(w, r, parts[0])
		} else if len(parts) == 2 {
			s.DeleteObject(w, r, parts[0], parts[1])
		} else {
			utils.WriteErrorXML(w, "Not Found", http.StatusNotFound)
		}
	default:
		utils.WriteErrorXML(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) InitBucketMetadata() error {
	bucketFile := filepath.Join(s.baseDir, "buckets.csv")
	if _, err := os.Stat(bucketFile); os.IsNotExist(err) {
		file, err := os.Create(bucketFile)
		if err != nil {
			return err
		}
		defer file.Close()

		writer := csv.NewWriter(file)
		return writer.Write([]string{"Name", "CreationTime", "LastModifiedTime", "Status"})
	}
	return nil
}
