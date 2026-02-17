package main

import (
	"fmt"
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
		count int // передаваемое значение count
		want  int // ожидаемое количество кафе в ответе
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
	}
	for _, cafes := range cafeList {
		requests = append(requests, struct {
			count int
			want  int
		}{count: 100, want: len(cafes)})
	}

	for city := range cafeList {
		for _, req := range requests {
			response := httptest.NewRecorder()
			reqURL := fmt.Sprintf("/cafe?city=%s&count=%d", city, req.count)
			httpReq := httptest.NewRequest("GET", reqURL, nil)

			handler.ServeHTTP(response, httpReq)

			require.Equal(t, http.StatusOK, response.Code)

			countCafe := strings.Split(strings.TrimSpace(response.Body.String()), ",")

			expectedCount := min(req.count, len(cafeList[city]))

			if expectedCount == 0 {
				require.Len(t, countCafe, 1)
				assert.Empty(t, countCafe[0])
			} else {
				require.Len(t, countCafe, expectedCount)
			}
		}
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string
		wantCount int
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
		{search: "", wantCount: 5},
	}
	for _, req := range requests {
		response := httptest.NewRecorder()
		reqURL := fmt.Sprintf("/cafe?city=moscow&search=%s", req.search)
		httpReq := httptest.NewRequest("GET", reqURL, nil)

		handler.ServeHTTP(response, httpReq)

		require.Equal(t, http.StatusOK, response.Code)

		matchСounter := strings.Split(strings.TrimSpace(response.Body.String()), ",")

		expectedCount := req.wantCount

		if expectedCount == 0 {
			require.Len(t, matchСounter, 1)
			assert.Empty(t, matchСounter[0])
			continue
		} else {
			require.Len(t, matchСounter, expectedCount)
		}

		assert.Equal(t, req.wantCount, len(matchСounter))

		for _, cafe := range matchСounter {
			assert.True(t, strings.Contains(strings.ToLower(cafe), strings.ToLower(req.search)),
				"название кафе %s не содержит фрагмент поиска %s", cafe, req.search)
		}
	}
}
