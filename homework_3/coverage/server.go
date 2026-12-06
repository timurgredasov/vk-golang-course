package main

import (
	"encoding/json"
	"encoding/xml"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Row struct {
	ID        int    `xml:"id"`
	GUID      string `xml:"guid"`
	IsActive  bool   `xml:"isActive"`
	Balance   string `xml:"balance"`
	Picture   string `xml:"picture"`
	Age       int    `xml:"age"`
	EyeColor  string `xml:"eyeColor"`
	FirstName string `xml:"first_name"`
	LastName  string `xml:"last_name"`
	Gender    string `xml:"gender"`
	Company   string `xml:"company"`
	Email     string `xml:"email"`
	Phone     string `xml:"phone"`
	Address   string `xml:"address"`
	About     string `xml:"about"`
}

func (r Row) Name() string {
	return r.FirstName + " " + r.LastName
}

type Rows struct {
	Version string `xml:"version,attr"`
	List    []Row  `xml:"row"`
}

var datasetPath = "dataset.xml"

func SearchServer(w http.ResponseWriter, r *http.Request) {
	// Тут писать SearchServer
	rows := new(Rows)
	xmlFile, err := os.ReadFile(datasetPath)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	err1 := xml.Unmarshal(xmlFile, &rows)
	if err1 != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	query := r.URL.Query().Get("query")
	orderField := r.URL.Query().Get("order_field")
	orderBy := r.URL.Query().Get("order_by")

	var result []Row

	if query != "" {
		for _, row := range rows.List {
			if strings.Contains(strings.ToLower(row.Name()), strings.ToLower(query)) ||
				strings.Contains(strings.ToLower(row.About), strings.ToLower(query)) {
				result = append(result, row)
			}
		}
	} else {
		for _, row := range rows.List {
			result = append(result, row)
		}
	}

	if orderField == "" {
		orderField = "name"
	} else if orderField != "name" && orderField != "age" && orderField != "id" {
		data, err := json.Marshal(SearchErrorResponse{Error: ErrorBadOrderField})
		if err != nil {
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		w.Write(data)
		return
	}

	switch orderBy {
	case "1":
		switch orderField {
		case "name":
			sort.Slice(result, func(i, j int) bool {
				return result[i].Name() < result[j].Name()
			})
		case "age":
			sort.Slice(result, func(i, j int) bool {
				return result[i].Age < result[j].Age
			})
		case "id":
			sort.Slice(result, func(i, j int) bool {
				return result[i].ID < result[j].ID
			})
		}
	case "-1":
		switch orderField {
		case "name":
			sort.Slice(result, func(i, j int) bool {
				return result[i].Name() > result[j].Name()
			})
		case "age":
			sort.Slice(result, func(i, j int) bool {
				return result[i].Age > result[j].Age
			})
		case "id":
			sort.Slice(result, func(i, j int) bool {
				return result[i].ID > result[j].ID
			})
		}
	}
	if offset < 0 || limit < 0 {
		data, _ := json.Marshal(result[:0])
		w.Write(data)
		return
	}
	if offset != 0 && limit != 0 {

		if len(result) < offset {
			data, _ := json.Marshal(result[:0])
			w.Write(data)
			return
		}
		finalIndex := offset + limit
		if len(result) < finalIndex {
			finalIndex = len(result)
		}
		data, _ := json.Marshal(result[offset:finalIndex])
		w.Write(data)
		return
	} else if limit != 0 {
		if len(result) < limit {
			limit = len(result)
		}
		data, _ := json.Marshal(result[:limit])
		w.Write(data)
		return
	}
	data, _ := json.Marshal(result[offset:])
	w.Write(data)
	return
}
