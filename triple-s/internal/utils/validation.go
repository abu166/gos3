package utils

import (
	"encoding/xml"
	"net/http"
	"regexp"
	"strings"
)

type Response struct {
	XMLName xml.Name `xml:"response"`
	Message string   `xml:"message"`
	Code    int      `xml:"code"`
}

func IsValidBucketName(bucketName string) bool {
	if len(bucketName) < 3 || len(bucketName) > 63 {
		return false
	}

	if match, _ := regexp.MatchString(`^\d+\.\d+\.\d+\.\d+$`, bucketName); match {
		return false
	}

	validName := regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*[a-z0-9]$`)
	if !validName.MatchString(bucketName) {
		return false
	}

	if strings.Contains(bucketName, "..") || strings.Contains(bucketName, "--") {
		return false
	}

	return true
}

func WriteErrorXML(w http.ResponseWriter, message string, code int) {
	resp := Response{
		Message: message,
		Code:    code,
	}
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(code)
	xmlResponse, err := xml.MarshalIndent(resp, "", "  ")
	if err != nil {
		http.Error(w, "Error generating XML response", http.StatusInternalServerError)
		return
	}
	w.Write(xmlResponse)
}
