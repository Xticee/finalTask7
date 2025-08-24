package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		endpoint string
		expected int
	}{
		{
			endpoint: "/cafe?count=0&city=moscow",
			expected: 0,
		},
		{
			endpoint: "/cafe?count=1&city=moscow",
			expected: 1,
		},
		{
			endpoint: "/cafe?count=2&city=moscow",
			expected: 2,
		},
		{
			endpoint: "/cafe?count=100&city=moscow",
			expected: min(100, len(cafeList["moscow"])),
		},
	}

	for _, r := range requests {

		response := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, r.endpoint, nil)

		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)

		cafe := strings.Split(response.Body.String(), ",")
		length := len(cafe)
		if cafe[0] == "" {
			length = 0
		}

		assert.Equal(t, r.expected, length)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		endpoint string
		expected int
	}{
		{
			endpoint: "/cafe?city=moscow&search=фасоль",
			expected: 0,
		},
		{
			endpoint: "/cafe?city=moscow&search=кофе",
			expected: 2,
		},
		{
			endpoint: "/cafe?city=moscow&search=вилка",
			expected: 1,
		},
	}

	for _, r := range requests {

		response := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, r.endpoint, nil)

		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)

		cafeList := strings.Split(response.Body.String(), ",")
		length := len(cafeList)
		if cafeList[0] == "" {
			length = 0
		}
		require.Equal(t, r.expected, length)
		if length == 0 {
			continue
		}

		substr := strings.ToLower(req.FormValue("search"))
		ok := true
		for _, cafe := range cafeList {
			if !strings.Contains(strings.ToLower(cafe), substr) {
				ok = false
				break
			}
		}

		assert.True(t, ok)
	}
}
