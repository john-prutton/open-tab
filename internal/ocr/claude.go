package ocr

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/anthropics/anthropic-sdk-go"

	"github.com/google/uuid"

	"go-test/internal/store"
)

const extractToolName = "extract_line_items"

const extractSystemPrompt = "You are a receipt OCR extractor. Call the extract_line_items tool exactly once with every line item visible on the receipt. Skip subtotals, taxes, tips, and totals — only individual items. Use unit price, not line total. If a quantity is not shown, use 1."

type extractedItems struct {
	Items []struct {
		Name       string `json:"name"`
		PriceCents int    `json:"price_cents"`
		Quantity   int    `json:"quantity"`
	} `json:"items"`
}

func Extract(ctx context.Context, img []byte) ([]*store.Item, error) {
	if len(img) == 0 {
		return nil, fmt.Errorf("empty image")
	}
	mediaType := http.DetectContentType(img)
	b64 := base64.StdEncoding.EncodeToString(img)

	tool := anthropic.ToolParam{
		Name:        extractToolName,
		Description: anthropic.String("Record every line item visible on the receipt."),
		InputSchema: anthropic.ToolInputSchemaParam{
			Properties: map[string]any{
				"items": map[string]any{
					"type":        "array",
					"description": "Every line item on the receipt, in the order they appear.",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"name":        map[string]any{"type": "string", "description": "Item name as printed on the receipt."},
							"price_cents": map[string]any{"type": "integer", "description": "Unit price in cents (e.g. 1299 for $12.99)."},
							"quantity":    map[string]any{"type": "integer", "description": "Quantity ordered. Use 1 if not shown."},
						},
						"required": []string{"name", "price_cents", "quantity"},
					},
				},
			},
			Required: []string{"items"},
		},
	}

	client := anthropic.NewClient()
	resp, err := client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeOpus4_7,
		MaxTokens: 4096,
		System: []anthropic.TextBlockParam{
			{Text: extractSystemPrompt},
		},
		Tools:      []anthropic.ToolUnionParam{{OfTool: &tool}},
		ToolChoice: anthropic.ToolChoiceParamOfTool(extractToolName),
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(
				anthropic.NewImageBlockBase64(mediaType, b64),
				anthropic.NewTextBlock("Extract every line item from this receipt."),
			),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("claude messages: %w", err)
	}

	for _, block := range resp.Content {
		tu, ok := block.AsAny().(anthropic.ToolUseBlock)
		if !ok || tu.Name != extractToolName {
			continue
		}
		var out extractedItems
		if err := json.Unmarshal([]byte(tu.JSON.Input.Raw()), &out); err != nil {
			return nil, fmt.Errorf("parse tool input: %w", err)
		}
		items := make([]*store.Item, 0, len(out.Items))
		for _, it := range out.Items {
			q := it.Quantity
			if q < 1 {
				q = 1
			}
			items = append(items, &store.Item{
				ID:       uuid.NewString(),
				Name:     it.Name,
				Price:    it.PriceCents,
				Quantity: q,
				Claims:   map[string]int{},
			})
		}
		return items, nil
	}
	return nil, fmt.Errorf("claude returned no %s tool call (stop_reason=%s)", extractToolName, resp.StopReason)
}
