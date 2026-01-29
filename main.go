package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

type PageData struct {
	Ingredients string
	Response    string
	Error       string
}

type RequestBox struct {
	Contents []struct {
		Parts []struct {
			Text string `json:"text"`
		} `json:"parts"`
	} `json:"contents"`
}

type ResponseBox struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

func main() {
	godotenv.Load()

	// Menentukan rute URL utama
	http.HandleFunc("/", handleHome)

	fmt.Println("Program berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("views/index.html"))
	data := PageData{}

	if r.Method == http.MethodPost {
		ingredients := r.FormValue("ingredients")
		data.Ingredients = ingredients

		res, err := askGemini(ingredients)
		if err != nil {
			data.Error = "Wah, AI nya lagi bermasalah: " + err.Error()
		} else {
			data.Response = res
		}
	}

	tmpl.Execute(w, data)
}

func askGemini(userInput string) (string, error) {
	apiKey := os.Getenv("GEMINI_API_KEY")

	url := "https://generativelanguage.googleapis.com/v1beta/models/gemini-2.5-flash:generateContent?key=" + apiKey

	prompt := fmt.Sprintf(`Kamu adalah seorang Chef yang handal dan mampu menggunakan bahan seadanya di dapur, buatkan resep masakan dari bahan: %s. 

	PENTING: 
	1. JANGAN gunakan tanda bintang (**) atau format Markdown.
	2. Gunakan format judul ini: [NAMA MASAKAN]
	3. Gunakan sub-judul KAPITAL: "BAHAN-BAHAN:" dan "LANGKAH MEMASAK:"
	4. Gunakan angka (1, 2, 3) untuk langkah-langkah.
	5. Berikan tips singkat di akhir dengan awalan "TIPS CHEF:".`, userInput)
	
	reqBody := RequestBox{}
	reqBody.Contents = append(reqBody.Contents, struct {
		Parts []struct {
			Text string `json:"text"`
		} `json:"parts"`
	}{
		Parts: []struct {
			Text string `json:"text"`
		}{{Text: prompt}},
	})


	jsonBytes, _ := json.Marshal(reqBody)

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonBytes))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		fmt.Println("❌ Error Detail dari Google:", string(body))
		return "", fmt.Errorf("Google Error: %s", resp.Status)
	}

	var result ResponseBox
	err = json.Unmarshal(body, &result)
	if err != nil {
		return "", err
	}

	if len(result.Candidates) > 0 {
		return result.Candidates[0].Content.Parts[0].Text, nil
	}

	return "Chef Gemini lagi bingung mau masak apa...", nil
}
