package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/eduardopaino/monday-tui/internal/model"
)

const (
	MondayAPIURL = "https://api.monday.com/v2"
	APIVersion   = "2023-10"
)

type Client struct {
	token      string
	httpClient *http.Client
}

func NewClient(token string) *Client {
	return &Client{
		token:      token,
		httpClient: &http.Client{},
	}
}

type graphQLRequest struct {
	Query     string                 `json:"query"`
	Variables map[string]interface{} `json:"variables,omitempty"`
}

type graphQLResponse struct {
	Data   json.RawMessage `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

func (c *Client) doRequest(query string, variables map[string]interface{}) (json.RawMessage, error) {
	reqBody, err := json.Marshal(graphQLRequest{
		Query:     query,
		Variables: variables,
	})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", MondayAPIURL, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", c.token)
	req.Header.Set("API-Version", APIVersion)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var gqlResp graphQLResponse
	if err := json.NewDecoder(resp.Body).Decode(&gqlResp); err != nil {
		return nil, err
	}

	if len(gqlResp.Errors) > 0 {
		return nil, fmt.Errorf("GraphQL error: %s", gqlResp.Errors[0].Message)
	}

	return gqlResp.Data, nil
}

// GetMe identifica o usuário associado ao token atual.
func (c *Client) GetMe() (*model.User, error) {
	query := `query {
		me {
			id
			name
			email
			title
			url
		}
	}`

	data, err := c.doRequest(query, nil)
	if err != nil {
		return nil, err
	}

	var result struct {
		Me model.User `json:"me"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return &result.Me, nil
}

// GetBoards busca a lista de quadros (Boards).
func (c *Client) GetBoards() ([]model.Board, error) {
	query := `query {
		boards (limit: 50) {
			id
			name
			description
			board_kind
		}
	}`

	data, err := c.doRequest(query, nil)
	if err != nil {
		return nil, err
	}

	var result struct {
		Boards []model.Board `json:"boards"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	return result.Boards, nil
}

func (c *Client) getBoardColumns(boardID string) ([]model.BoardColumn, error) {
	query := `query ($boardId: [ID!]) {
		boards(ids: $boardId) {
			columns {
				id
				title
				type
			}
		}
	}`

	data, err := c.doRequest(query, map[string]interface{}{
		"boardId": []string{boardID},
	})
	if err != nil {
		return nil, err
	}

	var result struct {
		Boards []struct {
			Columns []model.BoardColumn `json:"columns"`
		} `json:"boards"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	if len(result.Boards) == 0 {
		return nil, fmt.Errorf("board not found")
	}

	return result.Boards[0].Columns, nil
}

func selectInterestingColumnIDs(columns []model.BoardColumn) (string, []string) {
	peopleColumnID := ""
	selected := make([]string, 0, 8)
	seen := map[string]struct{}{}

	for _, col := range columns {
		colType := strings.ToLower(col.Type)
		colID := strings.ToLower(col.ID)

		if colType == "people" || strings.Contains(colType, "person") {
			if peopleColumnID == "" {
				peopleColumnID = col.ID
			}
		}

		if colType == "status" || colType == "tags" || colType == "time_tracking" || colType == "people" || strings.Contains(colType, "person") || strings.Contains(colID, "est") || strings.Contains(colID, "estim") {
			if _, ok := seen[col.ID]; !ok {
				selected = append(selected, col.ID)
				seen[col.ID] = struct{}{}
			}
		}
	}

	return peopleColumnID, selected
}

func buildTimeTrackingValue(totalSeconds int) string {
	if totalSeconds < 0 {
		totalSeconds = 0
	}
	return fmt.Sprintf(`{"duration":%d,"running":false}`, totalSeconds)
}

func parseTimeTrackingDuration(raw string) (int, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return 0, false
	}

	var payload map[string]any
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return 0, false
	}

	duration := 0
	switch value := payload["duration"].(type) {
	case float64:
		duration = int(value)
	case string:
		parsed, err := strconv.Atoi(value)
		if err == nil {
			duration = parsed
		}
	}

	running, _ := payload["running"].(bool)
	return duration, running
}

func explainTimeTrackingError(err error) error {
	if err == nil {
		return nil
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "time tracking") || strings.Contains(msg, "not supported") || strings.Contains(msg, "unsupported") || strings.Contains(msg, "column value") {
		return fmt.Errorf("a API do Monday rejeitou a escrita na coluna nativa de time tracking: %w", err)
	}
	return err
}

func (c *Client) GetTimeTrackingInfo(itemID string) (*model.TimeTrackingInfo, error) {
	query := `query ($itemId: [ID!]) {
		items(ids: $itemId) {
			id
			board {
				id
			}
			column_values {
				id
				type
				text
				value
			}
		}
	}`

	data, err := c.doRequest(query, map[string]interface{}{
		"itemId": []string{itemID},
	})
	if err != nil {
		return nil, err
	}

	var result struct {
		Items []struct {
			ID    string `json:"id"`
			Board struct {
				ID string `json:"id"`
			} `json:"board"`
			ColumnValues []model.ColumnValue `json:"column_values"`
		} `json:"items"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	if len(result.Items) == 0 {
		return nil, fmt.Errorf("item %s não encontrado", itemID)
	}

	item := result.Items[0]
	for _, cv := range item.ColumnValues {
		if strings.EqualFold(cv.Type, "time_tracking") || strings.Contains(strings.ToLower(cv.ID), "time_tracking") {
			duration, running := parseTimeTrackingDuration(cv.Value)
			return &model.TimeTrackingInfo{
				ItemID:          item.ID,
				BoardID:         item.Board.ID,
				ColumnID:        cv.ID,
				DurationSeconds: duration,
				Running:         running,
			}, nil
		}
	}

	return nil, fmt.Errorf("coluna de time tracking não encontrada para o item %s", itemID)
}

func (c *Client) updateTimeTrackingWithChangeColumnValue(boardID, itemID, columnID string, totalSeconds int) error {
	query := `mutation ($boardId: ID!, $itemId: ID!, $columnId: String!, $value: JSON!) {
		change_column_value(board_id: $boardId, item_id: $itemId, column_id: $columnId, value: $value) {
			id
		}
	}`

	_, err := c.doRequest(query, map[string]interface{}{
		"boardId":  boardID,
		"itemId":   itemID,
		"columnId": columnID,
		"value":    buildTimeTrackingValue(totalSeconds),
	})
	return err
}

func (c *Client) updateTimeTrackingWithChangeMultipleColumns(boardID, itemID, columnID string, totalSeconds int) error {
	query := `mutation ($boardId: ID!, $itemId: ID!, $columnValues: JSON!) {
		change_multiple_column_values(board_id: $boardId, item_id: $itemId, column_values: $columnValues) {
			id
		}
	}`

	payload := fmt.Sprintf(`{"%s":{"duration":%d,"running":false}}`, columnID, max(0, totalSeconds))
	_, err := c.doRequest(query, map[string]interface{}{
		"boardId":      boardID,
		"itemId":       itemID,
		"columnValues": payload,
	})
	return err
}

func (c *Client) SyncTimeTrackingDelta(itemID string, deltaSeconds int) (*model.TimeTrackingUpdateResult, error) {
	info, err := c.GetTimeTrackingInfo(itemID)
	if err != nil {
		return nil, err
	}

	newTotal := info.DurationSeconds + deltaSeconds
	if newTotal < 0 {
		newTotal = 0
	}

	if err := c.updateTimeTrackingWithChangeColumnValue(info.BoardID, itemID, info.ColumnID, newTotal); err != nil {
		fallbackErr := c.updateTimeTrackingWithChangeMultipleColumns(info.BoardID, itemID, info.ColumnID, newTotal)
		if fallbackErr != nil {
			return nil, explainTimeTrackingError(fmt.Errorf("change_column_value: %w | change_multiple_column_values: %v", err, fallbackErr))
		}
	}

	verified, err := c.GetTimeTrackingInfo(itemID)
	if err != nil {
		return nil, fmt.Errorf("o update foi enviado, mas a verificação falhou: %w", err)
	}
	if verified.DurationSeconds != newTotal {
		return nil, fmt.Errorf("o Monday retornou %d segundos após a atualização; esperado %d", verified.DurationSeconds, newTotal)
	}

	return &model.TimeTrackingUpdateResult{
		ItemID:       itemID,
		BoardID:      verified.BoardID,
		ColumnID:     verified.ColumnID,
		TotalSeconds: verified.DurationSeconds,
	}, nil
}

// GetBoardItems busca os itens atribuídos ao usuário atual dentro do board usando uma query leve.
func (c *Client) GetBoardItems(boardID string) ([]model.Group, error) {
	columns, err := c.getBoardColumns(boardID)
	if err != nil {
		return nil, err
	}

	peopleColumnID, selectedColumnIDs := selectInterestingColumnIDs(columns)

	query := `query ($boardId: [ID!], $columnIds: [String!]) {
		boards(ids: $boardId) {
			items_page(limit: 25) {
				items {
					id
					name
					created_at
					updated_at
					group {
						id
						title
						color
					}
					column_values(ids: $columnIds) {
						id
						text
						type
					}
				}
			}
		}
	}`

	variables := map[string]interface{}{
		"boardId":   []string{boardID},
		"columnIds": selectedColumnIDs,
	}

	if peopleColumnID != "" {
		query = `query ($boardId: [ID!], $peopleColumnId: ID!, $columnIds: [String!]) {
			boards(ids: $boardId) {
				items_page(
					limit: 25
					query_params: {
						rules: [{
							column_id: $peopleColumnId
							compare_value: ["assigned_to_me"]
							operator: any_of
						}]
						operator: and
					}
				) {
					items {
						id
						name
						created_at
						updated_at
						group {
							id
							title
							color
						}
						column_values(ids: $columnIds) {
							id
							text
							type
						}
					}
				}
			}
		}`
		variables["peopleColumnId"] = peopleColumnID
	}

	data, err := c.doRequest(query, variables)
	if err != nil {
		return nil, err
	}

	var result struct {
		Boards []struct {
			ItemsPage struct {
				Items []struct {
					model.Item
					Group model.Group `json:"group"`
				} `json:"items"`
			} `json:"items_page"`
		} `json:"boards"`
	}

	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	if len(result.Boards) == 0 {
		return nil, fmt.Errorf("board not found")
	}

	groupOrder := make([]string, 0)
	groupMap := make(map[string]*model.Group)
	for _, item := range result.Boards[0].ItemsPage.Items {
		group := item.Group
		if strings.TrimSpace(group.ID) == "" {
			group.ID = "ungrouped"
			group.Title = "Ungrouped"
		}

		if _, ok := groupMap[group.ID]; !ok {
			copyGroup := group
			copyGroup.Items = nil
			groupMap[group.ID] = &copyGroup
			groupOrder = append(groupOrder, group.ID)
		}

		groupMap[group.ID].Items = append(groupMap[group.ID].Items, item.Item)
	}

	groups := make([]model.Group, 0, len(groupOrder))
	for _, groupID := range groupOrder {
		groups = append(groups, *groupMap[groupID])
	}

	return groups, nil
}

// CreateUpdate cria um comentário/update em um item do Monday.
func (c *Client) CreateUpdate(itemID, body string) (string, error) {
	query := `mutation ($itemId: ID!, $body: String!) {
		create_update(item_id: $itemId, body: $body) {
			id
		}
	}`

	data, err := c.doRequest(query, map[string]interface{}{
		"itemId": itemID,
		"body":   body,
	})
	if err != nil {
		return "", err
	}

	var result struct {
		CreateUpdate struct {
			ID string `json:"id"`
		} `json:"create_update"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return "", err
	}

	return result.CreateUpdate.ID, nil
}

// GetSubitems busca subitens de um item específico.
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func (c *Client) GetSubitems(itemID string) ([]model.Item, error) {
	query := `query ($itemId: [ID!]) {
		items (ids: $itemId) {
			subitems {
				id
				name
				created_at
				updated_at
				column_values {
					id
					text
					type
					value
				}
			}
		}
	}`

	variables := map[string]interface{}{
		"itemId": []string{itemID},
	}

	data, err := c.doRequest(query, variables)
	if err != nil {
		return nil, err
	}

	var result struct {
		Items []struct {
			Subitems []model.Item `json:"subitems"`
		} `json:"items"`
	}

	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}

	if len(result.Items) == 0 {
		return nil, fmt.Errorf("item not found")
	}

	return result.Items[0].Subitems, nil
}
