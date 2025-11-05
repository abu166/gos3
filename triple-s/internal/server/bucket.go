// internal/server/bucket.go
package server

import (
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"triple-s/internal/models"
	"triple-s/internal/utils"
)

func (s *Server) CreateBucket(w http.ResponseWriter, r *http.Request, bucketName string) {
	if !utils.IsValidBucketName(bucketName) {
		utils.WriteErrorXML(w, "Invalid bucket name", http.StatusBadRequest)
		return
	}

	if s.BucketExists(bucketName) {
		utils.WriteErrorXML(w, "Bucket already exists", http.StatusConflict)
		return
	}

	bucketDir := filepath.Join(s.baseDir, bucketName)
	if err := os.MkdirAll(bucketDir, 0o755); err != nil {
		utils.WriteErrorXML(w, "Failed to create bucket", http.StatusInternalServerError)
		return
	}

	now := time.Now()
	metadata := models.BucketMetadata{
		Name:         bucketName,
		CreationTime: now,
		LastModified: now,
	}

	if err := s.AddBucketMetadata(metadata); err != nil {
		os.RemoveAll(bucketDir)
		utils.WriteErrorXML(w, "Failed to create bucket metadata", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (s *Server) BucketExists(bucketName string) bool {
	bucketDir := filepath.Join(s.baseDir, bucketName)
	_, err := os.Stat(bucketDir)
	return err == nil
}

func (s *Server) AddBucketMetadata(metadata models.BucketMetadata) error {
	file, err := os.OpenFile(
		filepath.Join(s.baseDir, "buckets.csv"),
		os.O_APPEND|os.O_WRONLY,
		0o644,
	)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	return writer.Write([]string{
		metadata.Name,
		metadata.CreationTime.Format(time.RFC3339),
		metadata.LastModified.Format(time.RFC3339),
	})
}

func (s *Server) ListBuckets(w http.ResponseWriter) {
	buckets, err := s.GetBucketList()
	if err != nil {
		utils.WriteErrorXML(w, "Failed to list buckets", http.StatusInternalServerError)
		return
	}

	result := models.ListAllMyBucketsResult{
		Buckets: models.Buckets{Bucket: buckets},
		Owner: models.Owner{
			DisplayName: "triple-s-owner",
			ID:          "123",
		},
	}

	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(http.StatusOK)
	xml.NewEncoder(w).Encode(result)
}

func (s *Server) GetBucketList() ([]models.Bucket, error) {
	file, err := os.Open(filepath.Join(s.baseDir, "buckets.csv"))
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	// // Skip header
	// _, err = reader.Read()
	// if err != nil {
	// 	return nil, err
	// }

	var buckets []models.Bucket
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

		creationTime, _ := time.Parse(time.RFC3339, record[1])
		buckets = append(buckets, models.Bucket{
			Name:         record[0],
			CreationDate: creationTime,
		})
	}

	return buckets, nil
}

func (s *Server) DeleteBucket(w http.ResponseWriter, r *http.Request, bucketName string) {
	if bucketName == "" {
		w.Header().Set("Content-Type", "application/xml")
		http.Error(w, `<Error><Code>BadRequest</Code><Message>Bucket name is required</Message></Error>`, http.StatusBadRequest)
		return
	}

	// Проверяем, существует ли бакет
	if !s.BucketExists(bucketName) {
		w.Header().Set("Content-Type", "application/xml")
		http.Error(w, `<Error><Code>NotFound</Code><Message>Bucket not found</Message></Error>`, http.StatusNotFound)
		return
	}

	// Проверяем, пуст ли бакет (не содержит файлов)
	bucketDir := filepath.Join(s.baseDir, bucketName)
	if !s.IsBucketEmpty(bucketDir) {
		w.Header().Set("Content-Type", "application/xml")
		http.Error(w, `<Error><Code>Conflict</Code><Message>Bucket is not empty</Message></Error>`, http.StatusConflict)
		return
	}

	// Удаляем бакет и его метаданные
	if err := os.RemoveAll(bucketDir); err != nil {
		w.Header().Set("Content-Type", "application/xml")
		http.Error(w, `<Error><Code>InternalError</Code><Message>Failed to delete bucket</Message></Error>`, http.StatusInternalServerError)
		return
	}

	if err := s.RemoveBucketMetadata(bucketName); err != nil {
		http.Error(w, "Failed to update metadata", http.StatusInternalServerError)
		return
	}

	// Возвращаем 204 No Content при успешном удалении
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) IsBucketEmpty(bucketDir string) bool {
	files, err := ioutil.ReadDir(bucketDir)
	if err != nil {
		log.Printf("Error reading directory %s: %v", bucketDir, err)
		return false
	}
	for _, file := range files {
		fmt.Println(file)
		if len(files) == 1 && file.Name() == "objects.csv" || file.Name() == "buckets.csv" || file.Name() == "object.csv" || file.Name() == "bucket.csv" {
			return true
		}
	}
	return len(files) == 0 // Если в каталоге нет файлов, бакет пуст
}

func (s *Server) RemoveBucketMetadata(bucketName string) error {
	metadataFile := filepath.Join(s.baseDir, "buckets.csv")

	file, err := os.OpenFile(metadataFile, os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	var records [][]string
	var found bool

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		if record[0] == bucketName {
			found = true
			continue
		}
		records = append(records, record)
	}
	if !found {
		return fmt.Errorf("bucket metadata not found")
	}

	file.Seek(0, 0)  // перемещает указатель чтения/записи файла
	file.Truncate(0) // изменяет размер файла

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.WriteAll(records); err != nil {
		return err
	}
	return nil
}
