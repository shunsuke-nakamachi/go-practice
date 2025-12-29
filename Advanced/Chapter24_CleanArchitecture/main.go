package main

import (
	"errors"
	"fmt"
)

// --- Domain Layer ---
type User struct {
	ID   string
	Name string
}

// Repository Interface (ここがキモ)
type UserRepository interface {
	FindByID(id string) (*User, error)
}

// --- Usecase Layer ---
type UserUsecase struct {
	repo UserRepository
}

func (u *UserUsecase) GetGreeting(id string) (string, error) {
	user, err := u.repo.FindByID(id)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Hello, %s!", user.Name), nil
}

// --- Infrastructure Layer (具体的な実装) ---
type MySQLUserRepository struct{}

func (r *MySQLUserRepository) FindByID(id string) (*User, error) {
	fmt.Println("[DB] SQL実行: SELECT * FROM users WHERE id =", id)
	return &User{ID: id, Name: "Real MySQL User"}, nil
}

// --- Test Mock (テスト用の偽物) ---
type MockUserRepository struct{}

func (r *MockUserRepository) FindByID(id string) (*User, error) {
	if id == "unknown" {
		return nil, errors.New("not found")
	}
	return &User{ID: id, Name: "Mock User"}, nil
}

func main() {
	// 【本番環境のイメージ】
	realRepo := &MySQLUserRepository{}
	usecase := UserUsecase{repo: realRepo}
	fmt.Println(usecase.GetGreeting("123"))

	// 【テスト環境のイメージ】
	// 本物のDBを立ち上げなくても、インターフェースを満たせば何でも渡せる
	mockRepo := &MockUserRepository{}
	testUsecase := UserUsecase{repo: mockRepo}
	fmt.Println(testUsecase.GetGreeting("456"))
}
