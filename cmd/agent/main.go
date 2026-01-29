package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"ai-browser-agent/internal/agent"
	"ai-browser-agent/internal/llm"

	"github.com/playwright-community/playwright-go"
)

func main() {
    pw, err := playwright.Run()
    if err != nil {
        panic(err)
    }

    wd, err := os.Getwd()
    if err != nil {
        panic(err)
    }

    llmClient := llm.NewOpenAI() // создаём LLM клиента

    userDataDir := filepath.Join(wd, "profile")

    browser, err := pw.Chromium.LaunchPersistentContext(
        userDataDir,
        playwright.BrowserTypeLaunchPersistentContextOptions{
            Headless: playwright.Bool(false),
        },
    )
    if err != nil {
        panic(err)
    }

    page, err := browser.NewPage()
    if err != nil {
        panic(err)
    }
    
    startURL := "https://lavka.yandex.ru/"

    if len(os.Args) > 1{
        startURL = os.Args[1]
    }

    _, err = page.Goto(startURL)
    if err != nil {
        panic(err)
    }

	task := "Find more information about this domain"

for {
    obs, err := agent.ObservePage(page)
    if err != nil {
        panic(err)
    }

    action, err := agent.DecideNextAction(task, *obs, llmClient)
    if err != nil {
        if strings.Contains(err.Error(),"429"){
            fmt.Println("429 Много запросов. Недостаточно токенов. ждём 10 секунд")
            time.Sleep(10 * time.Second)
        }else{
            panic(err)
        }
    }

    println("ACTION:", action.Type, action.Target)

    if action.Type == "done" {
        println("Task completed")
        break
    }

    err = agent.ExecuteAction(page, &action)
    if err != nil {
        fmt.Println("Damn Action detected: ",action)
        println("Enter: \"YES\" to continue")

        var answer string

        fmt.Scanf("%s",&answer)
        if strings.ToLower(answer) != "yes" && strings.ToLower(answer) != "y" {
            break
        }
    }
    
    page.WaitForTimeout(1000)
}


    select {}
}
