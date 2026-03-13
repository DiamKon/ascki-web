package utils

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// Test 1: Ελέγχει αν η buildAscii παράγει σωστό αποτέλεσμα για το "Hello"
func TestBuildAscii(t *testing.T) {
	// Mock banner data (πολύ απλοποιημένο για το τεστ)
	// Χρειάζονται 9 γραμμές ανά χαρακτήρα (32-126 ASCII)
	mockBanner := make([]string, 1000)
	for i := range mockBanner {
		mockBanner[i] = "#"
	}

	result, status := BuildAscii("Hello", mockBanner)
	if status != 200 {
		t.Errorf("Expected status 200, got %d", status)
	}
	if result == "" {
		t.Error("Expected non-empty string for 'Hello'")
	}
}

// Test 2: Ελέγχει αν το buildAscii πετάει 400 error σε ελληνικούς χαρακτήρες
func TestBuildAsciiInvalidChar(t *testing.T) {
	mockBanner := make([]string, 1000)
	_, status := BuildAscii("Γεια", mockBanner) // Ελληνικά (Non-ASCII)

	if status != 400 {
		t.Errorf("Expected status 400 for Greek characters, got %d", status)
	}
}

// Test 3: Ελέγχει αν ο Handler της αρχικής σελίδας επιστρέφει 200 OK
func TestMainHandler(t *testing.T) {
	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(MainHandler)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
}

// Test 4: Ελέγχει το POST request στο /ascii-art
func TestAsciiHandlerPOST(t *testing.T) {
	// Δημιουργούμε μια φόρμα με δεδομένα
	form := url.Values{}
	form.Add("text", "Test")
	form.Add("banner", "standard")

	req, _ := http.NewRequest("POST", "/ascii-art", strings.NewReader(form.Encode()))
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(AsciiHandler)
	handler.ServeHTTP(rr, req)

	// Εδώ περιμένουμε είτε 200 αν υπάρχουν τα αρχεία banners, είτε 404 αν λείπουν
	// Το σημαντικό είναι να μην κρασάρει (500)
	if rr.Code == http.StatusInternalServerError {
		t.Error("Handler crashed with 500 Internal Server Error")
	}
}
