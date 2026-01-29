package llm

type Message struct {
    Role    string
    Content string
}

type Client interface {
    Complete(messages []Message) (string, error)
}

// func (m *Message) NewMessage(role string, content string) *Message{
//     return &Message{
//         Role: role,
//         Content: content,
//     }
// }