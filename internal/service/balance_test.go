package service

import (
	"balance-service/internal/repository"
	"testing"
)

func newTestService() *BalanceService {
	repo := repository.NewBalanceRepository()
	return NewBalanceService(repo)
}

func TestDeposit(t *testing.T) {
	svc := newTestService()
	balance, err := svc.Deposit(1, 100)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if balance.Amount != 100 {
		t.Fatalf("expected 100, got %d", balance.Amount)
	}
}

func TestDeposit_InvalidAmount(t *testing.T) {
	svc := newTestService()
	_, err := svc.Deposit(1, -100)
	if err == nil {
		t.Fatal("expected error. got nil")
	}
}

func TestWithdraw(t *testing.T) {
	svc := newTestService()
	svc.Deposit(1, 100)
	balance, err := svc.Withdraw(1, 40)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if balance.Amount != 60 {
		t.Fatalf("expected 60, got %d", balance.Amount)
	}
}

func TestWithdraw_InsufficientFunds(t *testing.T) {
	svc := newTestService()
	svc.Deposit(1, 100)
	_, err := svc.Withdraw(1, 500)
	if err != ErrInsufficientFunds {
		t.Fatalf("expected ErrInsufficientFunds, got %v", err)
	}
}

func TestTransfer(t *testing.T) {
	svc := newTestService()
	svc.Deposit(1, 100)
	svc.Deposit(2, 200)
	err := svc.Transfer(1, 2, 50)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	b1, _ := svc.GetBalance(1)
	b2, _ := svc.GetBalance(2)
	if b1.Amount != 50 {
		t.Fatalf("expected 50, got %d", b1.Amount)
	}
	if b2.Amount != 250 {
		t.Fatalf("expected 250, got %d", b2.Amount)
	}

}
