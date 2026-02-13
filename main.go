package main

import (
	"Agent/prompts"
	"context"
	"fmt"
	"strings"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

const LoopRand = 10

func StartTask(ctx context.Context, query string) {
	tools := GenerateToolsMessage()

	systemPrompt, err := prompts.WithSystemMessage(prompts.GetAgentCoreSystemPrompt().SystemTmpl, tools)
	if err != nil {
		fmt.Println(err)
		return
	}

	client := openai.NewClient(
		option.WithAPIKey("sk-CTczA0L20fj7cekD7b7c8a08C8124bAd8655C472B60d2d12"),
		option.WithBaseURL("https://aihubmix.com/v1"),
	)

	fullPrompt := make([]string, 0)
	fullPrompt = append(fullPrompt, systemPrompt)

	for i := 0; i < LoopRand; i++ {
		fullPrompt = append(fullPrompt, query)

		chatCompletion, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
			Messages: []openai.ChatCompletionMessageParamUnion{
				openai.SystemMessage(strings.Join(fullPrompt, "\n\n")),
			},
			Model: "gemini-3-flash-preview-free",
		})
		if err != nil {
			panic(err)
		}

		println(chatCompletion.Choices[0].Message.Content)
	}
}

func main() {

}
