package llm

import (
    "context"
    "os"

    openai "github.com/sashabaranov/go-openai"
)

type OpenAIClient struct {
    client *openai.Client
}

func NewOpenAI() *OpenAIClient {
    return &OpenAIClient{
        client: openai.NewClient(os.Getenv("OPENAI_API_KEY")),
    }
}

func (o *OpenAIClient) Complete(messages []Message) (string, error) {
    msgs := []openai.ChatCompletionMessage{}

    for _, m := range messages {
        msgs = append(msgs, openai.ChatCompletionMessage{
            Role:    m.Role,
            Content: m.Content,
        })
    }

    resp, err := o.client.CreateChatCompletion(
        context.Background(),
        openai.ChatCompletionRequest{
            Model:    openai.GPT4oMini,
            Messages: msgs,
        },
    )
    if err != nil {
        return "", err
    }

    return resp.Choices[0].Message.Content, nil
}
