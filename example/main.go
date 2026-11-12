// Command example is a runnable demo of the httpx HTTP client.
//
// It walks through a full CRUD cycle against the public JSONPlaceholder
// API (https://jsonplaceholder.typicode.com), so no setup, API keys, or
// local server are needed.
//
// What it demonstrates:
//   - Building a client with a base URL, timeout, and default headers
//   - GET (list with query params, and single item with a path param)
//   - POST with a JSON body
//   - PUT (full replace) and PATCH (partial update using pointer fields)
//   - DELETE with a status check
//   - Decoding responses into typed structs with httpx.ToJSON
//
// Run it:
//
//	go run main.go
//
// Note: JSONPlaceholder is a fake API. Writes (POST/PUT/PATCH/DELETE) return
// realistic responses, but nothing is actually persisted.
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/thedevsaddam/httpx"
)

const (
	baseURL     = "https://jsonplaceholder.typicode.com"
	listLimit   = 5
	exampleID   = 1
	exampleUser = 1
)

// Todo represents a JSONPlaceholder todo resource.
type Todo struct {
	ID        int    `json:"id"`
	UserID    int    `json:"userId"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

// CreateTodo is the payload for creating a todo.
type CreateTodo struct {
	UserID    int    `json:"userId"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

// UpdateTodo is the payload for replacing a todo (PUT).
// Every field is sent, so a PUT overwrites the whole resource.
type UpdateTodo struct {
	ID        int    `json:"id"`
	UserID    int    `json:"userId"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

// PatchTodo is the payload for a partial update (PATCH).
// Pointer fields let us tell an omitted field apart from its zero value,
// e.g. Completed=false must be sent, while Completed=nil must not.
type PatchTodo struct {
	Title     *string `json:"title,omitempty"`
	Completed *bool   `json:"completed,omitempty"`
}

// TodoService is a small typed wrapper around httpx for the todos API.
type TodoService struct {
	client *httpx.Client
}

// NewTodoService builds a client with a base URL, timeout and default headers.
func NewTodoService() *TodoService {
	return &TodoService{
		client: httpx.New(
			httpx.WithBaseURL(baseURL),
			httpx.WithTimeout(10*time.Second),
			httpx.WithHeader("Accept", "application/json"),
		),
	}
}

// List calls GET /todos, optionally filtered with ?userId=<userID>.
// Pass 0 to skip the filter. Results are capped by listLimit.
func (s *TodoService) List(ctx context.Context, userID int) ([]Todo, error) {
	req := s.client.GET("/todos").QueryParam("_limit", fmt.Sprint(listLimit))

	if userID > 0 {
		req = req.QueryParam("userId", fmt.Sprint(userID))
	}

	return httpx.ToJSON[[]Todo](req.Do(ctx))
}

// Get calls GET /todos/{id}.
func (s *TodoService) Get(ctx context.Context, id int) (Todo, error) {
	return httpx.ToJSON[Todo](
		s.client.GET("/todos/{id}").PathParam("id", fmt.Sprint(id)).Do(ctx),
	)
}

// Create calls POST /todos.
func (s *TodoService) Create(ctx context.Context, input CreateTodo) (Todo, error) {
	return httpx.ToJSON[Todo](
		s.client.POST("/todos").JSON(input).Do(ctx),
	)
}

// Update calls PUT /todos/{id} (full replacement).
func (s *TodoService) Update(ctx context.Context, id int, input UpdateTodo) (Todo, error) {
	return httpx.ToJSON[Todo](
		s.client.PUT("/todos/{id}").
			PathParam("id", fmt.Sprint(id)).
			JSON(input).
			Do(ctx),
	)
}

// Patch calls PATCH /todos/{id} (partial update).
func (s *TodoService) Patch(ctx context.Context, id int, input PatchTodo) (Todo, error) {
	return httpx.ToJSON[Todo](
		s.client.PATCH("/todos/{id}").
			PathParam("id", fmt.Sprint(id)).
			JSON(input).
			Do(ctx),
	)
}

// Delete calls DELETE /todos/{id}.
func (s *TodoService) Delete(ctx context.Context, id int) error {
	resp, err := s.client.DELETE("/todos/{id}").PathParam("id", fmt.Sprint(id)).Do(ctx)
	if err != nil {
		return err
	}
	defer resp.Close()

	if !resp.IsSuccess() {
		return fmt.Errorf("delete todo failed: HTTP %s", resp.Status)
	}

	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run holds the demo so deferred cleanup (cancel) always executes;
// log.Fatal in main would skip defers.
func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	todoSvc := NewTodoService()

	// 1. LIST
	section("LIST TODOS")

	todos, err := todoSvc.List(ctx, exampleUser)
	if err != nil {
		return fmt.Errorf("List Todos: %w", err)
	}
	for _, t := range todos {
		fmt.Printf("ID: %d | User: %d | Title: %s | Completed: %t\n",
			t.ID, t.UserID, t.Title, t.Completed)
	}

	// 2. GET
	section("GET TODO")

	todo, err := todoSvc.Get(ctx, exampleID)
	if err != nil {
		return fmt.Errorf("Get Todo: %w", err)
	}
	fmt.Printf("%+v\n", todo)

	// 3. CREATE
	section("CREATE TODO")

	created, err := todoSvc.Create(ctx, CreateTodo{
		UserID:    exampleUser,
		Title:     "Learn Go HTTP client",
		Completed: false,
	})
	if err != nil {
		return fmt.Errorf("Create Todo: %w", err)
	}
	fmt.Printf("Created: %+v\n", created)

	// 4. UPDATE (PUT: complete replacement)
	section("UPDATE TODO")

	updated, err := todoSvc.Update(ctx, exampleID, UpdateTodo{
		ID:        exampleID,
		UserID:    exampleUser,
		Title:     "Learn Go and REST APIs",
		Completed: true,
	})
	if err != nil {
		return fmt.Errorf("UpdateTodo: %w", err)
	}
	fmt.Printf("Updated: %+v\n", updated)

	// 5. PATCH (partial update)
	section("PATCH TODO")

	newTitle := "Learn Go with httpx"
	completed := false

	patched, err := todoSvc.Patch(ctx, exampleID, PatchTodo{
		Title:     &newTitle,
		Completed: &completed,
	})
	if err != nil {
		return fmt.Errorf("Patch Todo: %w", err)
	}
	fmt.Printf("Patched: %+v\n", patched)

	// 6. DELETE
	section("DELETE TODO")

	if err := todoSvc.Delete(ctx, exampleID); err != nil {
		return fmt.Errorf("Delete Todo: %w", err)
	}
	fmt.Println("Todo deleted successfully")

	return nil
}

// section prints a banner so each step is easy to find in the output.
func section(title string) {
	fmt.Printf("\n========== %s ==========\n", title)
}
