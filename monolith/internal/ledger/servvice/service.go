package servvice

import (
	"context"

	"github.com/Chintukr2004/gowallet/monolith/internal/ledger/model"
	"github.com/Chintukr2004/gowallet/monolith/internal/ledger/repository"
	walletRepo "github.com/Chintukr2004/gowallet/monolith/internal/wallet/repository"
)

type LedgerService interface {
	RecocilWalletBalance(ctx context.Context, userID string) (bool, float64, float64, error)
	GetMutationHistory(ctx context.Context, userID string) ([]model.LedgerEntry, error)
}

type ledgerService struct {
	ledgerRepo repository.LedgerRepository
	walletRepo walletRepo.WalletRepository
}

func NewLedgerService(lrepo repository.LedgerRepository, wRepo walletRepo.WalletRepository) LedgerService {
	return &ledgerService{
		ledgerRepo: lrepo,
		walletRepo: wRepo,
	}

}

func (s *ledgerService) RecocilWalletBalance(ctx context.Context, userID string) (bool, float64, float64, error) {
	wallet, err := s.walletRepo.GetByUserID(ctx, userID)
	if err != nil {
		return false, 0, 0, err
	}

	calculatedBalace, err := s.ledgerRepo.GetBalanceByWalletID(ctx, wallet.ID)
	if err != nil {
		return false, 0, 0, err
	}

	isConsistent := wallet.Balance == calculatedBalace
	return isConsistent, wallet.Balance, calculatedBalace, nil
}

func (s *ledgerService) GetMutationHistory(ctx context.Context, userID string) ([]model.LedgerEntry, error) {
	wallet, err := s.walletRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.ledgerRepo.GetEntriesByWalletID(ctx, wallet.ID)
}
