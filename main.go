package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

var (
	wallosURL string
	apiKey    string
	authToken string
)

func init() {
	wallosURL = strings.TrimRight(os.Getenv("WALLOS_URL"), "/")
	apiKey = os.Getenv("WALLOS_API_KEY")
	authToken = os.Getenv("MCP_AUTH_TOKEN")
	if wallosURL == "" {
		wallosURL = "http://localhost:8282"
	}
}

func wallosGet(path string, extraParams map[string]string) (json.RawMessage, error) {
	u, _ := url.Parse(wallosURL + path)
	q := u.Query()
	q.Set("api_key", apiKey)
	for k, v := range extraParams {
		if v != "" {
			q.Set(k, v)
		}
	}
	u.RawQuery = q.Encode()

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(u.String())
	if err != nil {
		return nil, fmt.Errorf("GET %s failed: %w", path, err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(data))
	}
	return json.RawMessage(data), nil
}

func wallosPost(path string, formData map[string]string) (json.RawMessage, error) {
	form := url.Values{}
	form.Set("api_key", apiKey)
	for k, v := range formData {
		form.Set(k, v)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.PostForm(wallosURL+path, form)
	if err != nil {
		return nil, fmt.Errorf("POST %s failed: %w", path, err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(data))
	}
	return json.RawMessage(data), nil
}

func pretty(v json.RawMessage) string {
	var out any
	if json.Unmarshal(v, &out) == nil {
		b, _ := json.MarshalIndent(out, "", "  ")
		return string(b)
	}
	return string(v)
}

func getArgs(req mcp.CallToolRequest) map[string]any {
	if m, ok := req.Params.Arguments.(map[string]any); ok {
		return m
	}
	return map[string]any{}
}

func handleListSubscriptions(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := getArgs(req)
	params := map[string]string{}
	if v, ok := args["member_ids"].(string); ok {
		params["member"] = v
	}
	if v, ok := args["category_ids"].(string); ok {
		params["category"] = v
	}
	if v, ok := args["payment_method_ids"].(string); ok {
		params["payment"] = v
	}
	if v, ok := args["state"].(string); ok {
		if v == "active" {
			params["state"] = "0"
		} else {
			params["state"] = "1"
		}
	}
	if v, ok := args["sort"].(string); ok {
		params["sort"] = v
	}

	result, err := wallosGet("/api/subscriptions/get_subscriptions.php", params)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(pretty(result)), nil
}

func handleCreateSubscription(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := getArgs(req)
	form := map[string]string{}

	for _, key := range []string{"name", "currency_code", "billing_period", "category_name",
		"payment_method_name", "payer_user_name", "start_date", "next_payment", "notes", "url"} {
		if v, ok := args[key].(string); ok && v != "" {
			form[key] = v
		}
	}
	if v, ok := args["price"].(float64); ok {
		form["price"] = fmt.Sprintf("%.2f", v)
	}
	for _, key := range []string{"currency_id", "billing_frequency", "category_id",
		"payment_method_id", "payer_user_id", "notify_days_before"} {
		if v, ok := args[key].(float64); ok {
			form[key] = fmt.Sprintf("%d", int(v))
		}
	}
	for _, key := range []string{"auto_renew", "notify"} {
		if v, ok := args[key].(bool); ok {
			if v {
				form[key] = "1"
			} else {
				form[key] = "0"
			}
		}
	}

	result, err := wallosPost("/api/subscriptions/create_subscription.php", form)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(pretty(result)), nil
}

func handleEditSubscription(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := getArgs(req)
	idF, ok := args["id"].(float64)
	if !ok {
		return mcp.NewToolResultError("id is required"), nil
	}
	form := map[string]string{"id": fmt.Sprintf("%d", int(idF))}

	for _, key := range []string{"name", "currency_code", "billing_period", "category_name",
		"payment_method_name", "payer_user_name", "start_date", "next_payment", "notes", "url"} {
		if v, ok := args[key].(string); ok && v != "" {
			form[key] = v
		}
	}
	if v, ok := args["price"].(float64); ok {
		form["price"] = fmt.Sprintf("%.2f", v)
	}
	for _, key := range []string{"currency_id", "billing_frequency", "category_id",
		"payment_method_id", "payer_user_id", "notify_days_before"} {
		if v, ok := args[key].(float64); ok {
			form[key] = fmt.Sprintf("%d", int(v))
		}
	}
	for _, key := range []string{"auto_renew", "notify"} {
		if v, ok := args[key].(bool); ok {
			if v {
				form[key] = "1"
			} else {
				form[key] = "0"
			}
		}
	}

	result, err := wallosPost("/api/subscriptions/edit_subscription.php", form)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(pretty(result)), nil
}

func handleGetMasterData(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	type masterData struct {
		Categories     json.RawMessage `json:"categories"`
		Currencies     json.RawMessage `json:"currencies"`
		PaymentMethods json.RawMessage `json:"payment_methods"`
		Household      json.RawMessage `json:"household"`
	}

	cats, _ := wallosGet("/api/categories/get_categories.php", nil)
	curs, _ := wallosGet("/api/currencies/get_currencies.php", nil)
	pms, _ := wallosGet("/api/payment_methods/get_payment_methods.php", nil)
	hh, _ := wallosGet("/api/household/get_household.php", nil)

	md := masterData{
		Categories:     cats,
		Currencies:     curs,
		PaymentMethods: pms,
		Household:      hh,
	}
	b, _ := json.MarshalIndent(md, "", "  ")
	return mcp.NewToolResultText(string(b)), nil
}

func handleAddCategory(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	name := req.GetString("name", "Category")
	form := map[string]string{"name": name}
	result, err := wallosPost("/api/categories/add_category.php", form)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(pretty(result)), nil
}

func handleUpdateCategory(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := getArgs(req)
	idF, ok := args["id"].(float64)
	if !ok {
		return mcp.NewToolResultError("id is required"), nil
	}
	name := req.GetString("name", "")
	if name == "" {
		return mcp.NewToolResultError("name is required"), nil
	}
	form := map[string]string{"id": fmt.Sprintf("%d", int(idF)), "name": name}
	result, err := wallosPost("/api/categories/update_category.php", form)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(pretty(result)), nil
}

func handleDeleteCategory(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	args := getArgs(req)
	idF, ok := args["id"].(float64)
	if !ok {
		return mcp.NewToolResultError("id is required"), nil
	}
	if int(idF) == 1 {
		return mcp.NewToolResultError("cannot delete the default category (ID: 1)"), nil
	}
	form := map[string]string{"id": fmt.Sprintf("%d", int(idF))}
	result, err := wallosPost("/api/categories/delete_category.php", form)
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	return mcp.NewToolResultText(pretty(result)), nil
}

func bearerAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if authToken == "" {
			next.ServeHTTP(w, r)
			return
		}
		auth := r.Header.Get("Authorization")
		if auth != "Bearer "+authToken {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error":"Unauthorized. Provide Authorization: Bearer <token> header."}`))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	s := server.NewMCPServer(
		"wallos-mcp",
		"1.0.0",
		server.WithToolCapabilities(true),
		server.WithRecovery(),
		server.WithInstructions("MCP server for Wallos — a self-hosted subscription tracker. Manage subscriptions, categories, and view master data."),
	)

	s.AddTool(mcp.NewTool("list_subscriptions",
		mcp.WithDescription("List all subscriptions with optional filters."),
		mcp.WithString("member_ids", mcp.Description("Comma-separated member IDs")),
		mcp.WithString("category_ids", mcp.Description("Comma-separated category IDs")),
		mcp.WithString("payment_method_ids", mcp.Description("Comma-separated payment method IDs")),
		mcp.WithString("state", mcp.Description("active or inactive")),
		mcp.WithString("sort", mcp.Description("Sort by: name, id, next_payment, price, payer_user_id, category_id, payment_method_id")),
	), handleListSubscriptions)

	s.AddTool(mcp.NewTool("create_subscription",
		mcp.WithDescription("Create a new subscription. Auto-creates categories/payment methods if needed."),
		mcp.WithString("name", mcp.Required(), mcp.Description("Subscription name")),
		mcp.WithNumber("price", mcp.Required(), mcp.Description("Price amount")),
		mcp.WithString("currency_code", mcp.Description("Currency code (USD, EUR, etc)")),
		mcp.WithNumber("currency_id", mcp.Description("Existing currency ID")),
		mcp.WithString("billing_period", mcp.Description("daily, weekly, monthly, yearly")),
		mcp.WithNumber("billing_frequency", mcp.Description("Billing frequency multiplier")),
		mcp.WithString("category_name", mcp.Description("Category name (auto-created if new)")),
		mcp.WithNumber("category_id", mcp.Description("Existing category ID")),
		mcp.WithString("payment_method_name", mcp.Description("Payment method name (auto-created if new)")),
		mcp.WithNumber("payment_method_id", mcp.Description("Existing payment method ID")),
		mcp.WithString("payer_user_name", mcp.Description("Payer household member name")),
		mcp.WithNumber("payer_user_id", mcp.Description("Payer user ID")),
		mcp.WithString("start_date", mcp.Description("Start date YYYY-MM-DD")),
		mcp.WithString("next_payment", mcp.Description("Next payment date YYYY-MM-DD")),
		mcp.WithBoolean("auto_renew", mcp.Description("Auto-renew (default true)")),
		mcp.WithString("notes", mcp.Description("Notes")),
		mcp.WithString("url", mcp.Description("Service URL")),
		mcp.WithBoolean("notify", mcp.Description("Send notifications")),
		mcp.WithNumber("notify_days_before", mcp.Description("Days before to notify")),
	), handleCreateSubscription)

	s.AddTool(mcp.NewTool("edit_subscription",
		mcp.WithDescription("Edit an existing subscription. Only provide fields to change."),
		mcp.WithNumber("id", mcp.Required(), mcp.Description("Subscription ID")),
		mcp.WithString("name", mcp.Description("New name")),
		mcp.WithNumber("price", mcp.Description("New price")),
		mcp.WithString("currency_code", mcp.Description("New currency code")),
		mcp.WithNumber("currency_id", mcp.Description("New currency ID")),
		mcp.WithString("billing_period", mcp.Description("New billing period")),
		mcp.WithNumber("billing_frequency", mcp.Description("New billing frequency")),
		mcp.WithString("category_name", mcp.Description("New category name")),
		mcp.WithNumber("category_id", mcp.Description("New category ID")),
		mcp.WithString("payment_method_name", mcp.Description("New payment method name")),
		mcp.WithNumber("payment_method_id", mcp.Description("New payment method ID")),
		mcp.WithString("start_date", mcp.Description("New start date")),
		mcp.WithString("next_payment", mcp.Description("New next payment date")),
		mcp.WithBoolean("auto_renew", mcp.Description("Auto-renew")),
		mcp.WithString("notes", mcp.Description("New notes")),
		mcp.WithString("url", mcp.Description("New URL")),
		mcp.WithBoolean("notify", mcp.Description("Notifications")),
		mcp.WithNumber("notify_days_before", mcp.Description("Days before to notify")),
	), handleEditSubscription)

	s.AddTool(mcp.NewTool("get_master_data",
		mcp.WithDescription("Get all master data: categories, currencies, payment methods, household members."),
	), handleGetMasterData)

	s.AddTool(mcp.NewTool("add_category",
		mcp.WithDescription("Add a new category."),
		mcp.WithString("name", mcp.Description("Category name (default: Category)")),
	), handleAddCategory)

	s.AddTool(mcp.NewTool("update_category",
		mcp.WithDescription("Update a category name."),
		mcp.WithNumber("id", mcp.Required(), mcp.Description("Category ID")),
		mcp.WithString("name", mcp.Required(), mcp.Description("New name")),
	), handleUpdateCategory)

	s.AddTool(mcp.NewTool("delete_category",
		mcp.WithDescription("Delete a category (cannot delete default ID 1 or in-use categories)."),
		mcp.WithNumber("id", mcp.Required(), mcp.Description("Category ID")),
	), handleDeleteCategory)

	transport := os.Getenv("MCP_TRANSPORT")
	port := os.Getenv("MCP_PORT")
	if port == "" {
		port = "8080"
	}

	switch transport {
	case "sse":
		log.Printf("Starting Wallos MCP SSE server on :%s", port)
		sseServer := server.NewSSEServer(s,
			server.WithSSEEndpoint("/sse"),
			server.WithMessageEndpoint("/message"),
		)
		if authToken != "" {
			log.Printf("Bearer auth enabled (token: %s...%s)", authToken[:4], authToken[len(authToken)-4:])
		}
		mux := http.NewServeMux()
		mux.Handle("/", bearerAuthMiddleware(sseServer))
		httpSrv := &http.Server{Addr: ":" + port, Handler: mux}
		if err := httpSrv.ListenAndServe(); err != nil {
			log.Fatal(err)
		}
	case "http":
		log.Printf("Starting Wallos MCP HTTP server on :%s", port)
		httpServer := server.NewStreamableHTTPServer(s)
		if err := httpServer.Start(":" + port); err != nil {
			log.Fatal(err)
		}
	default:
		log.Println("Starting Wallos MCP server (stdio)")
		if err := server.ServeStdio(s); err != nil {
			log.Fatal(err)
		}
	}
}
