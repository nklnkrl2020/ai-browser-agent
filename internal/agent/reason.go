package agent

import (
    "encoding/json"
    "fmt"
)

func BuildPrompt(task string, obs *Observation) string {
    b, _ := json.MarshalIndent(obs, "", "  ")

    return fmt.Sprintf(`
You are an autonomous web-browsing AI agent.

User task:
%s

Current page observation:
%s

Decide the NEXT single action.

Rules:
- Do NOT invent elements that are not present
- Use only visible elements
- If task is complete, return action type "done"
- If you need user input (login, credentials), return "ask_user"
- Never mention CSS selectors or HTML

Respond ONLY in valid JSON with fields:
type, target, value, reason
`, task, string(b))
}

// func DecideNextAction(task string, obs *Observation) (*Action, error) {
	
// 	prompt := BuildPrompt(task, obs)

// 	fmt.Println("PROMPT SENT TO LLM:")
//     fmt.Println(prompt)
	
// 	return &Action{
// 		Type: "done",
// 		Reason: "Stub reasoning — LLM not connected yet",
// 	},nil
// }