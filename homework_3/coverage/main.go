package main

import (
	"encoding/xml"
	"fmt"
	"os"
)

func main() {
	cli := SearchClient{
		AccessToken: "access",
		URL:         "search",
	}

	req := SearchRequest{
		Limit: 10,
		Query: "Timur",
	}
	cli.FindUsers(req)

	rows := new(Rows)
	xmlFile, _ := os.ReadFile("03_net1/99_hw/coverage/dataset.xml")
	err := xml.Unmarshal(xmlFile, &rows)
	if err != nil {
		panic(err)
	}
	fmt.Println(rows)
}
