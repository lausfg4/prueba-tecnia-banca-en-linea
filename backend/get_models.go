package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
)

type Model struct {
	Id   string `json:"id"`
	Name string `json:"name"`
	Pricing map[string]string `json:"pricing"`
	Architecture struct {
		InstructType string `json:"instruct_type"`
	} `json:"architecture"`
}

type Response struct {
	Data []Model `json:"data"`
}

func main() {
	resp, err := http.Get("https://openrouter.ai/api/v1/models")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer resp.Body.Close()
	
	body, _ := ioutil.ReadAll(resp.Body)
	var data Response
	json.Unmarshal(body, &data)
	
	for _, m := range data.Data {
		if strings.HasSuffix(m.Id, ":free") {
			fmt.Printf("- %s\n", m.Id)
		}
	}
}
