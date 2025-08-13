package grpcserver

import (
	"context"
	"fmt"
	"gw-exchanger/internal/storages"
	"log/slog"
	"strings"

	pb "proto-exchange/exchange"
)

type Server struct {
	pb.UnimplementedExchangeServiceServer
	log     *slog.Logger
	storage storages.RatesStorage
}

func New(log *slog.Logger, st storages.RatesStorage) *Server {
	return &Server{log: log, storage: st}
}

var allowed = map[string]struct{}{
	"USD": {}, "RUB": {}, "EUR": {},
}

func validateCur(cur string) error {
	cur = strings.ToUpper(cur)
	if _, ok := allowed[cur]; !ok {
		return fmt.Errorf("unsupported currency %s", cur)
	}
	return nil
}

func (s *Server) GetExchangeRateForCurrency(ctx context.Context, req *pb.CurrencyRequest) (*pb.ExchangeRateResponse, error) {
	if err := validateCur(req.GetFromCurrency()); err != nil {
		return nil, err
	}
	if err := validateCur(req.GetToCurrency()); err != nil {
		return nil, err
	}

	rate, err := s.storage.GetRate(strings.ToUpper(req.FromCurrency), strings.ToUpper(req.ToCurrency))
	if err != nil {
		return nil, err
	}

	return &pb.ExchangeRateResponse{
		FromCurrency: req.FromCurrency,
		ToCurrency:   req.ToCurrency,
		Rate:         rate,
	}, nil
}

func (s *Server) GetExchangeRates(ctx context.Context, _ *pb.Empty) (*pb.ExchangeRatesResponse, error) {
	rates, err := s.storage.GetAllRates()
	if err != nil {
		return nil, err
	}

	return &pb.ExchangeRatesResponse{Rates: rates}, nil
}
