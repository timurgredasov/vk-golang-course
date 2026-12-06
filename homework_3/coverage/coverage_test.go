package main

import (
	"encoding/json"
	"encoding/xml"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"
)

func TestSearchServer(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(SearchServer))
	defer ts.Close()
	resp, err := http.Get(ts.URL + "?order_field=banana")
	if err != nil {
		t.Fatalf("Can't get URL, error: %v", err)
	}
	defer resp.Body.Close()
	t.Log("Status:", resp.StatusCode)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("Server error: %v", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Can't get Body, error: %v", err)
	}

	figureOut := SearchErrorResponse{}
	err2 := json.Unmarshal(body, &figureOut)
	if err2 != nil {
		t.Fatalf("Decoding Error")
	}
	if figureOut.Error != ErrorBadOrderField {
		t.Errorf("Nigga, we got some errors: %v", figureOut.Error)
	}
	t.Log(string(body))
}

func TestFindUsers_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		user := User{
			ID:     1,
			Name:   "Timur",
			Age:    22,
			About:  "Go developer",
			Gender: "male",
		}
		users := []User{user}
		data, err := json.Marshal(users)
		if err != nil {
			t.Errorf("Error: %v", err)
			return
		}
		accessToken := r.Header.Get("AccessToken")
		if accessToken != "test-token" {
			t.Errorf("Error")
			return
		}
		w.Write(data)
	}))
	defer ts.Close()
	cli := SearchClient{
		AccessToken: "test-token",
		URL:         ts.URL,
	}
	searchReq := SearchRequest{
		Limit: 10,
	}
	result, err := cli.FindUsers(searchReq)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if result == nil || len(result.Users) != 1 || result.Users[0].ID != 1 || result.Users[0].Name != "Timur" {
		t.Fatalf("Error")
	}
}

func TestFindUsers_NextPage(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		users := []User{}
		for i := 0; i < 11; i++ {
			user := User{
				ID:     i,
				Name:   "Tim",
				Age:    19,
				About:  "Go developer",
				Gender: "Male",
			}
			users = append(users, user)
		}
		data, err := json.Marshal(users)
		if err != nil {
			t.Errorf("Error: %v", err)
			return
		}
		accessToken := r.Header.Get("AccessToken")
		if accessToken != "test-token" {
			t.Errorf("Error")
			return
		}
		w.Write(data)
	}))
	defer ts.Close()
	cli := SearchClient{
		AccessToken: "test-token",
		URL:         ts.URL,
	}
	searchReq := SearchRequest{
		Limit: 10,
	}
	result, err := cli.FindUsers(searchReq)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if result == nil || len(result.Users) != 10 || result.NextPage != true {
		t.Fatalf("Error")
	}
}

func TestFindUsers_NoNextPage(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		users := []User{}
		for i := 0; i < 10; i++ {
			user := User{
				ID:     i,
				Name:   "Tim",
				Age:    19,
				About:  "Go developer",
				Gender: "Male",
			}
			users = append(users, user)
		}
		data, err := json.Marshal(users)
		if err != nil {
			t.Errorf("Error: %v", err)
			return
		}
		accessToken := r.Header.Get("AccessToken")
		if accessToken != "test-token" {
			t.Errorf("Error")
			return
		}
		w.Write(data)
	}))
	defer ts.Close()
	cli := SearchClient{
		AccessToken: "test-token",
		URL:         ts.URL,
	}
	searchReq := SearchRequest{
		Limit: 10,
	}
	result, err := cli.FindUsers(searchReq)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if result == nil || len(result.Users) != 10 || result.NextPage {
		t.Fatalf("Error")
	}
}

func TestFindUsers_BadToken(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		accessToken := r.Header.Get("AccessToken")
		if accessToken != "test-token" {
			t.Errorf("Error")
			return
		}
	}))
	defer ts.Close()
	cli := SearchClient{
		AccessToken: "test-token",
		URL:         ts.URL,
	}
	searchReq := SearchRequest{
		Limit: 10,
	}
	_, err := cli.FindUsers(searchReq)
	if err == nil || err.Error() != "bad AccessToken" {
		t.Fatalf("Error!")
	}
}

func TestFindUsers_FatalError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		accessToken := r.Header.Get("AccessToken")
		if accessToken != "test-token" {
			t.Errorf("Error")
			return
		}
	}))
	defer ts.Close()
	cli := SearchClient{
		AccessToken: "test-token",
		URL:         ts.URL,
	}
	searchReq := SearchRequest{
		Limit: 10,
	}
	_, err := cli.FindUsers(searchReq)
	if err == nil || err.Error() != "SearchServer fatal error" {
		t.Fatalf("Error!")
	}
}

func TestFindUsers_BadOrderField(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		accessToken := r.Header.Get("AccessToken")
		if accessToken != "test-token" {
			t.Errorf("Error")
			return
		}
		searchErr := SearchErrorResponse{
			Error: ErrorBadOrderField,
		}
		data, err := json.Marshal(searchErr)
		if err != nil {
			t.Errorf("Error: %v", err)
			return
		}
		w.Write(data)
	}))
	defer ts.Close()
	cli := SearchClient{
		AccessToken: "test-token",
		URL:         ts.URL,
	}
	searchReq := SearchRequest{
		Limit:      10,
		OrderField: "banana",
	}
	_, err1 := cli.FindUsers(searchReq)
	s := "OrderField " + searchReq.OrderField + " invalid"
	if err1 == nil || err1.Error() != s {
		t.Fatalf("expected error %q, got %v", s, err1)
	}
}

func TestFindUsers_AnotherBadOrderField(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		accessToken := r.Header.Get("AccessToken")
		if accessToken != "test-token" {
			t.Errorf("Error")
			return
		}
		searchErr := SearchErrorResponse{
			Error: "some other error",
		}
		data, err := json.Marshal(searchErr)
		if err != nil {
			t.Errorf("Error: %v", err)
			return
		}
		w.Write(data)
	}))
	defer ts.Close()
	cli := SearchClient{
		AccessToken: "test-token",
		URL:         ts.URL,
	}
	searchReq := SearchRequest{
		Limit:      10,
		OrderField: "banana",
	}
	_, err1 := cli.FindUsers(searchReq)
	if err1 == nil || err1.Error() != "unknown bad request error: some other error" {
		t.Fatalf("error: %v", err1)
	}
}

func TestFindUsers_LimitMax(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		accessToken := r.Header.Get("AccessToken")
		if accessToken != "test-token" {
			t.Errorf("Error")
			return
		}
		if r.URL.Query().Get("limit") != "26" {
			t.Errorf("expected limit=26, got %s", r.URL.Query().Get("limit"))
		}
		w.Write([]byte("[]"))
	}))
	defer ts.Close()
	cli := SearchClient{
		AccessToken: "test-token",
		URL:         ts.URL,
	}
	searchReq := SearchRequest{
		Limit: 100,
	}
	_, err1 := cli.FindUsers(searchReq)
	if err1 != nil {
		t.Fatalf("unexpected error: %v", err1)
	}
}

func TestFindUsers_NegativeLimit(t *testing.T) {
	cli := SearchClient{URL: "http://govnyaha.com"}
	req := SearchRequest{Limit: -1}
	_, err := cli.FindUsers(req)
	if err == nil || err.Error() != "limit must be > 0" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFindUsers_NegativeOffset(t *testing.T) {
	cli := SearchClient{URL: "http://govnyaha.com"}
	req := SearchRequest{Offset: -1}
	_, err := cli.FindUsers(req)
	if err == nil || err.Error() != "offset must be > 0" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFindUsers_BadJSON(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("это не json"))
	}))
	defer ts.Close()
	cli := SearchClient{
		AccessToken: "test-token",
		URL:         ts.URL,
	}
	searchReq := SearchRequest{
		Limit: 10,
	}
	_, err1 := cli.FindUsers(searchReq)
	if err1 == nil {
		t.Fatalf("error: %v", err1)
	}
}

func TestFindUsers_Timeout(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()
	cli := SearchClient{
		URL: ts.URL,
	}
	searchReq := SearchRequest{
		Limit: 10,
	}
	_, err1 := cli.FindUsers(searchReq)
	if err1 == nil {
		t.Fatalf("error: %v", err1)
	}
}

func TestSearchServer_FindByName(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(SearchServer))
	defer ts.Close()
	resp, err := http.Get(ts.URL + "?query=Boyd")
	if err != nil {
		t.Fatalf("Can't get URL, error: %v", err)
	}
	defer resp.Body.Close()
	t.Log("Status:", resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Can't get Body, error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %v", resp.StatusCode)
	}
	var rows []Row
	err1 := json.Unmarshal(body, &rows)
	if err1 != nil {
		t.Fatalf("Error: %v", err1)
	}
	if len(rows) == 0 {
		t.Fatal("No users found")
	}
	if rows[0].FirstName != "Boyd" {
		t.Errorf("Wrong First Name, got: %s", rows[0].FirstName)
	}
}

func TestSearchServer_FindByAbout(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(SearchServer))
	defer ts.Close()
	resp, err := http.Get(ts.URL + "?query=" + url.QueryEscape("Nulla cillum enim voluptate"))
	if err != nil {
		t.Fatalf("Can't get URL, error: %v", err)
	}
	defer resp.Body.Close()
	t.Log("Status:", resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Can't get Body, error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %v", resp.StatusCode)
	}
	var rows []Row
	err1 := json.Unmarshal(body, &rows)
	if err1 != nil {
		t.Fatalf("Error: %v", err1)
	}
	if len(rows) == 0 {
		t.Fatal("No users found")
	}
	if rows[0].FirstName != "Boyd" {
		t.Errorf("Wrong First Name, got: %s", rows[0].FirstName)
	}
}

func TestSearchServer_SortByAgeAsc(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(SearchServer))
	defer ts.Close()
	resp, err := http.Get(ts.URL + "?order_field=age&order_by=1")
	if err != nil {
		t.Fatalf("Can't get URL, error: %v", err)
	}
	defer resp.Body.Close()
	t.Log("Status:", resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Can't get Body, error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %v", resp.StatusCode)
	}
	var rows []Row
	err1 := json.Unmarshal(body, &rows)
	if err1 != nil {
		t.Fatalf("Error: %v", err1)
	}
	if len(rows) == 0 {
		t.Fatal("No users found")
	}
	for i := 0; i < len(rows)-1; i++ {
		if rows[i+1].Age < rows[i].Age {
			t.Errorf("Wrong sort by age")
		}
	}
}

func TestSearchServer_SortByAgeDesc(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(SearchServer))
	defer ts.Close()
	resp, err := http.Get(ts.URL + "?order_field=age&order_by=-1")
	if err != nil {
		t.Fatalf("Can't get URL, error: %v", err)
	}
	defer resp.Body.Close()
	t.Log("Status:", resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Can't get Body, error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %v", resp.StatusCode)
	}
	var rows []Row
	err1 := json.Unmarshal(body, &rows)
	if err1 != nil {
		t.Fatalf("Error: %v", err1)
	}
	if len(rows) == 0 {
		t.Fatal("No users found")
	}
	for i := 0; i < len(rows)-1; i++ {
		if rows[i+1].Age > rows[i].Age {
			t.Errorf("Wrong sort by age")
		}
	}
}

func TestSearchServer_SortByIDAsc(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(SearchServer))
	defer ts.Close()
	resp, err := http.Get(ts.URL + "?order_field=id&order_by=1")
	if err != nil {
		t.Fatalf("Can't get URL, error: %v", err)
	}
	defer resp.Body.Close()
	t.Log("Status:", resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Can't get Body, error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %v", resp.StatusCode)
	}
	var rows []Row
	err1 := json.Unmarshal(body, &rows)
	if err1 != nil {
		t.Fatalf("Error: %v", err1)
	}
	if len(rows) == 0 {
		t.Fatal("No users found")
	}
	for i := 0; i < len(rows)-1; i++ {
		if rows[i+1].ID < rows[i].ID {
			t.Errorf("Wrong sort by ID")
		}
	}
}

func TestSearchServer_SortByIDDesc(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(SearchServer))
	defer ts.Close()
	resp, err := http.Get(ts.URL + "?order_field=id&order_by=-1")
	if err != nil {
		t.Fatalf("Can't get URL, error: %v", err)
	}
	defer resp.Body.Close()
	t.Log("Status:", resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Can't get Body, error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %v", resp.StatusCode)
	}
	var rows []Row
	err1 := json.Unmarshal(body, &rows)
	if err1 != nil {
		t.Fatalf("Error: %v", err1)
	}
	if len(rows) == 0 {
		t.Fatal("No users found")
	}
	for i := 0; i < len(rows)-1; i++ {
		if rows[i+1].ID > rows[i].ID {
			t.Errorf("Wrong sort by ID")
		}
	}
}

func TestSearchServer_SortByNameAsc(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(SearchServer))
	defer ts.Close()
	resp, err := http.Get(ts.URL + "?order_field=name&order_by=1")
	if err != nil {
		t.Fatalf("Can't get URL, error: %v", err)
	}
	defer resp.Body.Close()
	t.Log("Status:", resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Can't get Body, error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %v", resp.StatusCode)
	}
	var rows []Row
	err1 := json.Unmarshal(body, &rows)
	if err1 != nil {
		t.Fatalf("Error: %v", err1)
	}
	if len(rows) == 0 {
		t.Fatal("No users found")
	}
	for i := 0; i < len(rows)-1; i++ {
		if rows[i+1].Name() < rows[i].Name() {
			t.Errorf("Wrong sort by Name")
		}
	}
}

func TestSearchServer_SortByNameDesc(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(SearchServer))
	defer ts.Close()
	resp, err := http.Get(ts.URL + "?order_field=name&order_by=-1")
	if err != nil {
		t.Fatalf("Can't get URL, error: %v", err)
	}
	defer resp.Body.Close()
	t.Log("Status:", resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Can't get Body, error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %v", resp.StatusCode)
	}
	var rows []Row
	err1 := json.Unmarshal(body, &rows)
	if err1 != nil {
		t.Fatalf("Error: %v", err1)
	}
	if len(rows) == 0 {
		t.Fatal("No users found")
	}
	for i := 0; i < len(rows)-1; i++ {
		if rows[i+1].Name() > rows[i].Name() {
			t.Errorf("Wrong sort by Name")
		}
	}
}

func TestSearchServer_Pagination(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(SearchServer))
	defer ts.Close()
	resp, err := http.Get(ts.URL + "?order_field=id&order_by=1&offset=5&limit=10")
	if err != nil {
		t.Fatalf("Can't get URL, error: %v", err)
	}
	defer resp.Body.Close()
	t.Log("Status:", resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Can't get Body, error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %v", resp.StatusCode)
	}
	var rows []Row
	err1 := json.Unmarshal(body, &rows)
	if err1 != nil {
		t.Fatalf("Error: %v", err1)
	}
	if len(rows) != 10 || rows[0].ID != 5 || rows[len(rows)-1].ID != 14 {
		t.Fatal("Pagination error")
	}
}

func TestSearchServer_Limit(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(SearchServer))
	defer ts.Close()
	resp, err := http.Get(ts.URL + "?order_field=id&order_by=1&limit=5")
	if err != nil {
		t.Fatalf("Can't get URL, error: %v", err)
	}
	defer resp.Body.Close()
	t.Log("Status:", resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Can't get Body, error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %v", resp.StatusCode)
	}
	var rows []Row
	err1 := json.Unmarshal(body, &rows)
	if err1 != nil {
		t.Fatalf("Error: %v", err1)
	}
	if len(rows) != 5 || rows[0].ID != 0 || rows[len(rows)-1].ID != 4 {
		t.Fatal("Pagination error")
	}
}

func TestSearchServer_AnotherLimit(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(SearchServer))
	defer ts.Close()
	resp, err := http.Get(ts.URL + "?limit=-1")
	if err != nil {
		t.Fatalf("Can't get URL, error: %v", err)
	}
	defer resp.Body.Close()
	t.Log("Status:", resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Can't get Body, error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %v", resp.StatusCode)
	}
	var rows []Row
	err1 := json.Unmarshal(body, &rows)
	if err1 != nil {
		t.Fatalf("Error: %v", err1)
	}
	if len(rows) != 0 {
		t.Fatal("Pagination error")
	}
}

func TestSearchServer_OffsetOutOfRange(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(SearchServer))
	defer ts.Close()
	resp, err := http.Get(ts.URL + "?order_field=id&order_by=1&offset=100&limit=5")
	if err != nil {
		t.Fatalf("Can't get URL, error: %v", err)
	}
	defer resp.Body.Close()
	t.Log("Status:", resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Can't get Body, error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %v", resp.StatusCode)
	}
	var rows []Row
	err1 := json.Unmarshal(body, &rows)
	if err1 != nil {
		t.Fatalf("Error: %v", err1)
	}
	if len(rows) != 0 {
		t.Fatal("Offset error")
	}
}

func TestSearchServer_AnotherOffsetOutOfRange(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(SearchServer))
	defer ts.Close()
	resp, err := http.Get(ts.URL + "?offset=-1")
	if err != nil {
		t.Fatalf("Can't get URL, error: %v", err)
	}
	defer resp.Body.Close()
	t.Log("Status:", resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Can't get Body, error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %v", resp.StatusCode)
	}
	var rows []Row
	err1 := json.Unmarshal(body, &rows)
	if err1 != nil {
		t.Fatalf("Error: %v", err1)
	}
	if len(rows) != 0 {
		t.Fatal("Offset error")
	}
}

func TestSearchServer_EmptyQuery(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(SearchServer))
	defer ts.Close()
	resp, err := http.Get(ts.URL + "?order_field=id&order_by=1")
	if err != nil {
		t.Fatalf("Can't get URL, error: %v", err)
	}
	defer resp.Body.Close()
	t.Log("Status:", resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Can't get Body, error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %v", resp.StatusCode)
	}
	var rows []Row
	err1 := json.Unmarshal(body, &rows)
	if err1 != nil {
		t.Fatalf("Error: %v", err1)
	}
	if len(rows) != 35 || rows[0].ID != 0 || rows[len(rows)-1].ID != 34 {
		t.Fatal("Offset error")
	}
}

func TestSearchServer_DefaultOrderField(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(SearchServer))
	defer ts.Close()
	resp, err := http.Get(ts.URL + "?order_by=1")
	if err != nil {
		t.Fatalf("Can't get URL, error: %v", err)
	}
	defer resp.Body.Close()
	t.Log("Status:", resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Can't get Body, error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %v", resp.StatusCode)
	}
	var rows []Row
	err1 := json.Unmarshal(body, &rows)
	if err1 != nil {
		t.Fatalf("Error: %v", err1)
	}
	if len(rows) != 35 {
		t.Fatal("OrderField error")
	}
	for i := 0; i < len(rows)-1; i++ {
		if rows[i+1].Name() < rows[i].Name() {
			t.Fatalf("OrderField error")
		}
	}
}

func TestSearchServer_OrderByAsIs(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(SearchServer))
	defer ts.Close()
	resp, err := http.Get(ts.URL + "?order_by=0")
	if err != nil {
		t.Fatalf("Can't get URL, error: %v", err)
	}
	defer resp.Body.Close()
	t.Log("Status:", resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("Can't get Body, error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %v", resp.StatusCode)
	}
	var rows []Row
	err1 := json.Unmarshal(body, &rows)
	if err1 != nil {
		t.Fatalf("Error: %v", err1)
	}
	if len(rows) != 35 {
		t.Fatal("OrderField error")
	}
	xmlData, err := os.ReadFile(datasetPath)
	if err != nil {
		t.Fatal(err)
	}
	var original Rows
	err = xml.Unmarshal(xmlData, &original)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(rows); i++ {
		if original.List[i].ID != rows[i].ID {
			t.Fatalf("Index doesn't match at index %d", i)
		}
	}
}
