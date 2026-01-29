package agent

import(
	"github.com/playwright-community/playwright-go"
)

// type Element struct {
//     Type string // кнопки, ссылки, инпуты
//     Text string
// }

// type Observation struct {
//     Title    string
//     URL      string
//     Elements []Element
//     Text     string
// }

func ObservePage(page playwright.Page) (*Observation, error) {
    result, err := page.Evaluate(`() => {
        const elements = [];

        // Кнопки
        document.querySelectorAll("button").forEach(btn => {
            if (btn.innerText.trim()) {
                elements.push({
                    type: "button",
                    text: btn.innerText.trim()
                });
            }
        });

        // Ссылки
        document.querySelectorAll("a").forEach(a => {
            if (a.innerText.trim()) {
                elements.push({
                    type: "link",
                    text: a.innerText.trim()
                });
            }
        });
        
        // Инпуты
        document.querySelectorAll("input").forEach(input => {
            elements.push({
                type: "input",
                text: input.placeholder || input.name || ""
            });
        });

        return {
            title: document.title,
            url: location.href,
            text: document.body.innerText
            .replace(/\s+\n/g, "\n")
            .replace(/\n{3,}/g, "\n\n")
            .slice(0, 3000),
        
            elements
        };
    }`)
    if err != nil {
        return nil, err
    }

    data := result.(map[string]interface{})

    obs := &Observation{
        Title: data["title"].(string),
        URL:   data["url"].(string),
        Text:  data["text"].(string),
    }

    rawElements := data["elements"].([]interface{})
    for _, e := range rawElements {
        el := e.(map[string]interface{})
        obs.Elements = append(obs.Elements, Element{
            Type: el["type"].(string),
            Text: el["text"].(string),
        })
    }

    return obs, nil
}
