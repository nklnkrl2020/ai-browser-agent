package agent

import(
    llmPkg "ai-browser-agent/internal/llm"
    "encoding/json"
    ) 


func DecideNextAction(
    task string,
    obs Observation,
    llm llmPkg.Client,
) (Action, error) {

    prompt := `
You are an autonomous browser agent.

TASK:
` + task + `

PAGE:
Title: ` + obs.Title + `
Text: ` + obs.Text + `

AVAILABLE ACTIONS:
- click(selector)
- type(selector, text)
- done()

Return ONLY one action in JSON.
`
    
    resp, err := llm.Complete([]llmPkg.Message{
        {Role: "user", Content: prompt},
    })
    if err != nil {
        return Action{}, err
    }

    return ParseAction(resp)
}

func ParseAction(resp string) (Action, error) {
    var action Action
    err := json.Unmarshal([]byte(resp), &action)
    if err != nil {
        return Action{}, err
    }
    return action, nil
}
