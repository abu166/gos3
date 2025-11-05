// internal/server/object.go
package server

import (
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"triple-s/internal/models"
	"triple-s/internal/utils"
)

func (s *Server) PutObject(w http.ResponseWriter, r *http.Request, bucketName, objectKey string) {
	// Список запрещённых объектов для изменения
	forbiddenObjects := map[string]bool{
		"objects.csv": true,
		"buckets.csv": true,
		"object.csv":  true,
		"bucket.csv":  true,
		"main.go":     true,
		"README.md":   true,
		"triple-s":    true,
		"index.html":  true,
		"go.mod":      true,
		"app.log":     true,
	}

	// Проверяем, если объект находится в списке запрещённых
	if _, forbidden := forbiddenObjects[strings.ToLower(objectKey)]; forbidden {
		http.Error(w, "Operation not allowed on this object!", http.StatusForbidden)
		return
	}

	if !s.BucketExists(bucketName) {
		s.CreateBucket(w, r, bucketName)
	}

	if objectKey == "" || strings.Contains(objectKey, "..") {
		utils.WriteErrorXML(w, "Invalid object key", http.StatusBadRequest)
		return
	}

	if strings.ToLower(objectKey) == "objects.csv" || strings.ToLower(objectKey) == "buckets.csv" || strings.ToLower(objectKey) == "object.csv" || strings.ToLower(objectKey) == "bucket.csv" {
		utils.WriteErrorXML(w, "Operation not allowed", http.StatusForbidden)
		return
	}

	// Путь к объекту и директория бакета
	bucketDir := filepath.Join(s.baseDir, bucketName)
	objectPath := filepath.Join(bucketDir, objectKey)

	// Создаём файл объекта
	file, err := os.Create(objectPath)
	if err != nil {
		utils.WriteErrorXML(w, "Failed to create object", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Копируем содержимое запроса в файл объекта
	size, err := io.Copy(file, r.Body)
	if err != nil {
		utils.WriteErrorXML(w, "Failed to save object", http.StatusInternalServerError)
		return
	}

	metadata := models.ObjectMetadata{
		ObjectKey:    objectKey,
		ContentType:  r.Header.Get("Content-Type"),
		Size:         size,
		LastModified: time.Now(),
	}

	// Обновляем метаданные объекта в CSV
	if err := s.UpdateObjectMetadata(bucketDir, metadata); err != nil {
		utils.WriteErrorXML(w, "Failed to update object metadata", http.StatusInternalServerError)
		return
	}

	utils.WriteErrorXML(w, "Object '%s' uploaded successfully", http.StatusOK)
}

func (s *Server) DeleteObject(w http.ResponseWriter, r *http.Request, bucketName, objectKey string) {
	// Список запрещённых объектов для удаления
	forbiddenObjects := map[string]bool{
		"objects.csv": true,
		"buckets.csv": true,
		"object.csv":  true,
		"bucket.csv":  true,
		"main.go":     true,
		"README.md":   true,
		"triple-s":    true,
		"index.html":  true,
		"go.mod":      true,
		"app.log":     true,
	}

	// Проверяем, если объект находится в списке запрещённых
	if _, forbidden := forbiddenObjects[strings.ToLower(objectKey)]; forbidden {
		http.Error(w, "Operation not allowed on this object", http.StatusForbidden)
		return
	}

	if !s.BucketExists(bucketName) {
		utils.WriteErrorXML(w, "Bucket not found", http.StatusNotFound)
		return
	}

	objectPath := filepath.Join(s.baseDir, bucketName, objectKey)
	if err := os.Remove(objectPath); err != nil {
		if os.IsNotExist(err) {
			utils.WriteErrorXML(w, "Object not found", http.StatusNotFound)
		} else {
			utils.WriteErrorXML(w, "Failed to delete object", http.StatusInternalServerError)
		}
		return
	}

	if err := s.RemoveObjectMetadata(bucketName, objectKey); err != nil {
		utils.WriteErrorXML(w, "Failed to update metadata", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) UpdateObjectMetadata(bucketDir string, metadata models.ObjectMetadata) error {
	metadataFile := filepath.Join(bucketDir, "objects.csv")

	// Открываем или создаём файл objects.csv
	file, err := os.OpenFile(metadataFile, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()

	// Читаем существующие записи
	reader := csv.NewReader(file)
	var records [][]string
	found := false

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		// Если объект уже существует, обновляем запись
		if record[0] == metadata.ObjectKey {
			record = []string{
				metadata.ObjectKey,
				fmt.Sprintf("%d", metadata.Size),
				metadata.ContentType,
				metadata.LastModified.Format(time.RFC3339),
			}
			found = true
		}
		records = append(records, record)
	}

	// Если объект не найден, добавляем новую запись
	if !found {
		records = append(records, []string{
			metadata.ObjectKey,
			fmt.Sprintf("%d", metadata.Size),
			metadata.ContentType,
			metadata.LastModified.Format(time.RFC3339),
		})
	}

	// Перезаписываем файл object.csv
	file.Truncate(0)
	file.Seek(0, 0)

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.WriteAll(records); err != nil {
		return err
	}

	return nil
}

// GetObject возвращает объект и его метаданные.
func (s *Server) GetObject(w http.ResponseWriter, r *http.Request, bucketName, objectKey string) {
	if !s.BucketExists(bucketName) {
		utils.WriteErrorXML(w, "Bucket not found", http.StatusNotFound)
		return
	}

	objectPath := filepath.Join(s.baseDir, bucketName, objectKey)
	file, err := os.Open(objectPath)
	if err != nil {
		if os.IsNotExist(err) {
			utils.WriteErrorXML(w, "Object not found", http.StatusNotFound)
		} else {
			utils.WriteErrorXML(w, "Failed to retrieve object", http.StatusInternalServerError)
		}
		return
	}
	defer file.Close()

	metadata, err := s.GetObjectMetadata(bucketName, objectKey)
	if err != nil {
		utils.WriteErrorXML(w, "Failed to get object metadata", http.StatusInternalServerError)
		return
	}

	// Возвращаем метаданные объекта в формате XML
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(http.StatusOK)

	xmlMetadata := models.ObjectMetadata{
		ObjectKey:    metadata.ObjectKey,
		Size:         metadata.Size,
		ContentType:  metadata.ContentType,
		LastModified: metadata.LastModified,
	}

	encoder := xml.NewEncoder(w)
	encoder.Indent("", "  ")
	if err := encoder.Encode(xmlMetadata); err != nil {
		utils.WriteErrorXML(w, "Failed to encode XML metadata", http.StatusInternalServerError)
	}
}

// GetObjectMetadata считывает метаданные объекта из CSV.
func (s *Server) GetObjectMetadata(bucketName, objectKey string) (models.ObjectMetadata, error) {
	metadataFile := filepath.Join(s.baseDir, bucketName, "objects.csv")

	file, err := os.Open(metadataFile)
	if err != nil {
		return models.ObjectMetadata{}, err
	}
	defer file.Close()

	reader := csv.NewReader(file)

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return models.ObjectMetadata{}, err
		}

		if record[0] == objectKey {
			size, err := strconv.ParseInt(record[1], 10, 64)
			if err != nil {
				return models.ObjectMetadata{}, err
			}

			lastModified, err := time.Parse(time.RFC3339, record[3])
			if err != nil {
				return models.ObjectMetadata{}, fmt.Errorf("Invalid time format: %v", err)
			}

			return models.ObjectMetadata{
				ObjectKey:    record[0],
				Size:         size,
				ContentType:  record[2],
				LastModified: lastModified,
			}, nil
		}
	}

	return models.ObjectMetadata{}, fmt.Errorf("object metadata not found")
}

func (s *Server) RemoveObjectMetadata(bucketName, objectKey string) error {
	metadataFile := filepath.Join(s.baseDir, bucketName, "objects.csv")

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

		if record[0] == objectKey {
			found = true
			continue
		}
		records = append(records, record)
	}
	if !found {
		return fmt.Errorf("object metadata not found")
	}

	file.Seek(0, 0)
	file.Truncate(0)

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.WriteAll(records); err != nil {
		return err
	}
	return nil
}

func (s *Server) ListObjectsInBucket(w http.ResponseWriter, bucketName string) {
	// Путь к директории бакета
	bucketDir := filepath.Join(s.baseDir, bucketName)
	metadataFile := filepath.Join(bucketDir, "objects.csv")

	// Проверяем существует ли бакет
	if _, err := os.Stat(bucketDir); os.IsNotExist(err) {
		utils.WriteErrorXML(w, "Bucket not found", http.StatusNotFound)
		return
	}

	// Проверяем существует ли файл с метаданными объектов
	if _, err := os.Stat(metadataFile); os.IsNotExist(err) {
		utils.WriteErrorXML(w, "Object metadata not found", http.StatusNotFound)
		return
	}

	// Открываем файл с метаданными объектов
	file, err := os.Open(metadataFile)
	if err != nil {
		utils.WriteErrorXML(w, "Error opening objects metadata file", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Чтение и парсинг CSV
	reader := csv.NewReader(file)
	var objects []models.ObjectMetadata

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			utils.WriteErrorXML(w, "Error reading metadata", http.StatusInternalServerError)
			return
		}

		// Если данные в записи соответствуют формату: objectKey, size, contentType, lastModified
		objectKey := record[0]
		size, err := strconv.ParseInt(record[1], 10, 64)
		if err != nil {
			utils.WriteErrorXML(w, "Invalid object size format", http.StatusBadRequest)
			return
		}

		lastModified, err := time.Parse(time.RFC3339, record[3])
		if err != nil {
			utils.WriteErrorXML(w, "Invalid object last modified time format", http.StatusBadRequest)
			return
		}

		// Добавляем объект в список
		objects = append(objects, models.ObjectMetadata{
			ObjectKey:    objectKey,
			ContentType:  record[2], // пусто в вашем примере, но можно оставить как есть
			Size:         size,
			LastModified: lastModified,
		})
	}

	// Если объекты найдены, отправляем ответ в формате XML
	if len(objects) > 0 {
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusOK)

		// Формируем XML ответ
		xmlObjects, err := xml.MarshalIndent(objects, "", "  ")
		if err != nil {
			utils.WriteErrorXML(w, "Error encoding objects list", http.StatusInternalServerError)
			return
		}

		w.Write(xmlObjects)
	} else {
		utils.WriteErrorXML(w, "No objects found in the bucket", http.StatusNotFound)
	}
}
