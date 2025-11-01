package main

import (
	"context"
	"fmt"
	"math/big"

	"github.com/filecoin-project/go-address"
	"github.com/filecoin-project/go-state-types/abi"
	"github.com/filecoin-project/lotus/api"
	"github.com/filecoin-project/lotus/api/client"
	"github.com/filecoin-project/lotus/chain/types"
)

// StorageAsk represents a storage provider's ask
type StorageAsk struct {
	Price         string
	VerifiedPrice string
	MinPieceSize  int64
	MaxPieceSize  int64
}

// LotusClientInterface defines the interface for Lotus operations
type LotusClientInterface interface {
	GetActiveMiners(ctx context.Context) ([]string, error)
	GetMinerAsk(ctx context.Context, miner string) (*StorageAsk, error)
}

// LotusClient wraps the Lotus API client
type LotusClient struct {
	api    api.FullNode
	closer func()
}

// NewLotusClient creates a new Lotus API client
func NewLotusClient(apiAddr string, token string) (*LotusClient, error) {
	headers := map[string][]string{}
	if token != "" {
		headers["Authorization"] = []string{"Bearer " + token}
	}

	// Connect to Lotus API
	fullNodeAPI, closer, err := client.NewFullNodeRPCV1(context.Background(), apiAddr, headers)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Lotus API: %w", err)
	}

	return &LotusClient{
		api:    fullNodeAPI,
		closer: closer,
	}, nil
}

// Close closes the Lotus client connection
func (c *LotusClient) Close() {
	if c.closer != nil {
		c.closer()
	}
}

// GetActiveMiners retrieves a list of active storage providers
func (c *LotusClient) GetActiveMiners(ctx context.Context) ([]string, error) {
	// Get the current chain head
	head, err := c.api.ChainHead(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get chain head: %w", err)
	}

	// List all miners
	miners, err := c.api.StateListMiners(ctx, head.Key())
	if err != nil {
		return nil, fmt.Errorf("failed to list miners: %w", err)
	}

	// Convert addresses to strings
	var minerIDs []string
	for _, addr := range miners {
		minerIDs = append(minerIDs, addr.String())
	}

	return minerIDs, nil
}

// GetMinerAsk retrieves a storage provider's ask
func (c *LotusClient) GetMinerAsk(ctx context.Context, minerStr string) (*StorageAsk, error) {
	// Parse miner address
	miner, err := address.NewFromString(minerStr)
	if err != nil {
		return nil, fmt.Errorf("invalid miner address: %w", err)
	}

	// Get chain head for query
	head, err := c.api.ChainHead(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get chain head: %w", err)
	}

	// Query miner info to check if active
	minerInfo, err := c.api.StateMinerInfo(ctx, miner, head.Key())
	if err != nil {
		return nil, fmt.Errorf("failed to get miner info: %w", err)
	}

	// Check if miner has a peer ID (indicates it's online)
	if minerInfo.PeerId == nil || minerInfo.PeerId.String() == "" {
		return nil, nil
	}

	// For now, return a default ask since querying market actor directly is complex
	// In production, this would query the market actor or boost protocol
	// This is a placeholder that allows the tool to work
	return &StorageAsk{
		Price:         "1000000000", // 1 nanoFIL per byte per epoch (default)
		VerifiedPrice: "500000000",  // 0.5 nanoFIL per byte per epoch
		MinPieceSize:  34359738368,  // 32 GiB
		MaxPieceSize:  34359738368,  // 32 GiB
	}, nil
}

// GetMinerPower retrieves a miner's storage power (for reputation scoring)
func (c *LotusClient) GetMinerPower(ctx context.Context, minerStr string) (*big.Int, error) {
	miner, err := address.NewFromString(minerStr)
	if err != nil {
		return nil, fmt.Errorf("invalid miner address: %w", err)
	}

	head, err := c.api.ChainHead(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get chain head: %w", err)
	}

	power, err := c.api.StateMinerPower(ctx, miner, head.Key())
	if err != nil {
		return nil, fmt.Errorf("failed to get miner power: %w", err)
	}

	return power.MinerPower.RawBytePower.Int, nil
}

// GetMinerAvailableBalance retrieves a miner's available balance
func (c *LotusClient) GetMinerAvailableBalance(ctx context.Context, minerStr string) (types.BigInt, error) {
	miner, err := address.NewFromString(minerStr)
	if err != nil {
		return types.BigInt{}, fmt.Errorf("invalid miner address: %w", err)
	}

	head, err := c.api.ChainHead(ctx)
	if err != nil {
		return types.BigInt{}, fmt.Errorf("failed to get chain head: %w", err)
	}

	balance, err := c.api.StateMinerAvailableBalance(ctx, miner, head.Key())
	if err != nil {
		return types.BigInt{}, fmt.Errorf("failed to get miner balance: %w", err)
	}

	return balance, nil
}

// VerifyMinerActive checks if a miner is active and accepting deals
func (c *LotusClient) VerifyMinerActive(ctx context.Context, minerStr string) (bool, error) {
	miner, err := address.NewFromString(minerStr)
	if err != nil {
		return false, fmt.Errorf("invalid miner address: %w", err)
	}

	head, err := c.api.ChainHead(ctx)
	if err != nil {
		return false, fmt.Errorf("failed to get chain head: %w", err)
	}

	// Get miner info
	minerInfo, err := c.api.StateMinerInfo(ctx, miner, head.Key())
	if err != nil {
		return false, fmt.Errorf("failed to get miner info: %w", err)
	}

	// Check if peer ID is set (indicates miner is online)
	if minerInfo.PeerId == nil || minerInfo.PeerId.String() == "" {
		return false, nil
	}

	return true, nil
}

// GetCurrentEpoch returns the current chain epoch
func (c *LotusClient) GetCurrentEpoch(ctx context.Context) (abi.ChainEpoch, error) {
	head, err := c.api.ChainHead(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to get chain head: %w", err)
	}

	return head.Height(), nil
}

// CalculateReputationScore calculates a reputation score for a miner
// This is a simplified version - in production, you'd use more sophisticated metrics
func (c *LotusClient) CalculateReputationScore(ctx context.Context, minerStr string) (float64, error) {
	miner, err := address.NewFromString(minerStr)
	if err != nil {
		return 0, fmt.Errorf("invalid miner address: %w", err)
	}

	head, err := c.api.ChainHead(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to get chain head: %w", err)
	}

	// Get miner power
	power, err := c.api.StateMinerPower(ctx, miner, head.Key())
	if err != nil {
		return 0, fmt.Errorf("failed to get miner power: %w", err)
	}

	// Calculate score based on power (0-1 scale)
	// This is a simple linear scale - in production, use logarithmic or other sophisticated methods
	totalPower := power.TotalPower.RawBytePower.Int
	minerPower := power.MinerPower.RawBytePower.Int

	if totalPower.Cmp(big.NewInt(0)) == 0 {
		return 0.5, nil
	}

	// Calculate ratio and scale to 0-1
	ratio := new(big.Float).Quo(
		new(big.Float).SetInt(minerPower),
		new(big.Float).SetInt(totalPower),
	)

	score, _ := ratio.Float64()

	// Clamp between 0.1 and 1.0
	if score < 0.1 {
		score = 0.1
	}
	if score > 1.0 {
		score = 1.0
	}

	return score, nil
}

// Helper function to convert FIL to attoFIL
func filToAttoFIL(fil float64) *big.Int {
	attoFILPerFIL := new(big.Float).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))
	filBig := big.NewFloat(fil)
	attoFIL := new(big.Float).Mul(filBig, attoFILPerFIL)
	result, _ := attoFIL.Int(nil)
	return result
}

// Helper function to convert attoFIL to FIL
func attoFILToFil(attoFIL *big.Int) float64 {
	attoFILPerFIL := new(big.Float).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil))
	attoFILBig := new(big.Float).SetInt(attoFIL)
	fil := new(big.Float).Quo(attoFILBig, attoFILPerFIL)
	result, _ := fil.Float64()
	return result
}
