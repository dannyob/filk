package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ipld/go-car/v2"
)

func TestGenerateCAR_SingleFile(t *testing.T) {
	// Create test directory with a single file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	testContent := []byte("hello world")
	if err := os.WriteFile(testFile, testContent, 0644); err != nil {
		t.Fatal(err)
	}

	// Generate CAR file
	outputCAR := filepath.Join(tmpDir, "output.car")
	ctx := context.Background()
	result, err := generateCAR(ctx, testFile, outputCAR, 34359738368, true)
	if err != nil {
		t.Fatalf("generateCAR failed: %v", err)
	}

	// Verify CAR file was created
	if _, err := os.Stat(outputCAR); os.IsNotExist(err) {
		t.Errorf("CAR file not created at %s", outputCAR)
	}

	// Verify result contains expected fields
	if result.PieceCID == "" {
		t.Error("expected non-empty PieceCID")
	}
	if result.PieceSize == 0 {
		t.Error("expected non-zero PieceSize")
	}
	if result.DataCID == "" {
		t.Error("expected non-empty DataCID")
	}
	if result.FileSize == 0 {
		t.Error("expected non-zero FileSize")
	}
}

func TestGenerateCAR_Directory(t *testing.T) {
	// Create test directory with multiple files
	tmpDir := t.TempDir()
	sourceDir := filepath.Join(tmpDir, "source")
	if err := os.MkdirAll(sourceDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Create test files
	files := map[string]string{
		"file1.txt":        "content 1",
		"file2.txt":        "content 2",
		"subdir/file3.txt": "content 3",
	}

	for path, content := range files {
		fullPath := filepath.Join(sourceDir, path)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	// Generate CAR file
	outputCAR := filepath.Join(tmpDir, "output.car")
	ctx := context.Background()
	result, err := generateCAR(ctx, sourceDir, outputCAR, 34359738368, true)
	if err != nil {
		t.Fatalf("generateCAR failed: %v", err)
	}

	// Verify CAR file was created
	if _, err := os.Stat(outputCAR); os.IsNotExist(err) {
		t.Errorf("CAR file not created at %s", outputCAR)
	}

	// Verify result
	if result.PieceCID == "" {
		t.Error("expected non-empty PieceCID")
	}
	if result.DataCID == "" {
		t.Error("expected non-empty DataCID")
	}
}

func TestGenerateCAR_ValidCARFormat(t *testing.T) {
	// Create test file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("test content"), 0644); err != nil {
		t.Fatal(err)
	}

	// Generate CAR file
	outputCAR := filepath.Join(tmpDir, "output.car")
	ctx := context.Background()
	_, err := generateCAR(ctx, testFile, outputCAR, 34359738368, true)
	if err != nil {
		t.Fatalf("generateCAR failed: %v", err)
	}

	// Verify the CAR file is valid by reading it with go-car library
	carFile, err := os.Open(outputCAR)
	if err != nil {
		t.Fatalf("failed to open CAR file: %v", err)
	}
	defer carFile.Close()

	// Try to read the CAR file header and roots
	cr, err := car.NewBlockReader(carFile)
	if err != nil {
		t.Fatalf("failed to create CAR reader: %v", err)
	}

	// Verify we have at least one root
	roots := cr.Roots
	if len(roots) == 0 {
		t.Error("expected at least one root CID in CAR file")
	}

	// Verify we can read at least one block
	hasBlocks := false
	for {
		_, err := cr.Next()
		if err != nil {
			break
		}
		hasBlocks = true
	}

	if !hasBlocks {
		t.Error("expected at least one block in CAR file")
	}
}

func TestGenerateCAR_NonExistentSource(t *testing.T) {
	tmpDir := t.TempDir()
	outputCAR := filepath.Join(tmpDir, "output.car")
	ctx := context.Background()

	_, err := generateCAR(ctx, "/nonexistent/path", outputCAR, 34359738368, true)
	if err == nil {
		t.Error("expected error for non-existent source")
	}
}

func TestGenerateCAR_EmptyDirectory(t *testing.T) {
	// Create empty directory
	tmpDir := t.TempDir()
	sourceDir := filepath.Join(tmpDir, "empty")
	if err := os.MkdirAll(sourceDir, 0755); err != nil {
		t.Fatal(err)
	}

	outputCAR := filepath.Join(tmpDir, "output.car")
	ctx := context.Background()

	_, err := generateCAR(ctx, sourceDir, outputCAR, 34359738368, true)
	// Should handle empty directory gracefully (either error or create minimal CAR)
	if err != nil {
		// It's acceptable to error on empty directory
		if !strings.Contains(err.Error(), "empty") && !strings.Contains(err.Error(), "no files") {
			t.Errorf("expected specific error for empty directory, got: %v", err)
		}
	}
}

func TestGenerateCAR_CustomPieceSize(t *testing.T) {
	// Create test file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("test content"), 0644); err != nil {
		t.Fatal(err)
	}

	// Generate CAR with custom piece size (64 GiB)
	outputCAR := filepath.Join(tmpDir, "output.car")
	ctx := context.Background()
	customPieceSize := int64(68719476736) // 64 GiB

	result, err := generateCAR(ctx, testFile, outputCAR, customPieceSize, true)
	if err != nil {
		t.Fatalf("generateCAR failed: %v", err)
	}

	// Verify piece size matches or is appropriately padded
	if result.PieceSize == 0 {
		t.Error("expected non-zero piece size")
	}

	// The actual piece size might be padded to the next power of 2
	// or match the target, depending on implementation
	t.Logf("Target piece size: %d, actual: %d", customPieceSize, result.PieceSize)
}

func TestGenerateCAR_NoDag(t *testing.T) {
	// Create test file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("test content"), 0644); err != nil {
		t.Fatal(err)
	}

	// Generate CAR without DAG
	outputCAR := filepath.Join(tmpDir, "output.car")
	ctx := context.Background()

	result, err := generateCAR(ctx, testFile, outputCAR, 34359738368, false)
	if err != nil {
		t.Fatalf("generateCAR failed: %v", err)
	}

	// Should still generate a valid CAR
	if result.PieceCID == "" {
		t.Error("expected non-empty PieceCID")
	}
}

func TestGenerateCAR_UnixFSStructure(t *testing.T) {
	// Create test file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	testContent := []byte("hello world from UnixFS test")
	if err := os.WriteFile(testFile, testContent, 0644); err != nil {
		t.Fatal(err)
	}

	// Generate CAR file
	outputCAR := filepath.Join(tmpDir, "output.car")
	ctx := context.Background()
	result, err := generateCAR(ctx, testFile, outputCAR, 34359738368, true)
	if err != nil {
		t.Fatalf("generateCAR failed: %v", err)
	}

	// Verify CAR file was created
	if _, err := os.Stat(outputCAR); os.IsNotExist(err) {
		t.Errorf("CAR file not created at %s", outputCAR)
	}

	// Open and read the CAR file
	carFile, err := os.Open(outputCAR)
	if err != nil {
		t.Fatalf("failed to open CAR file: %v", err)
	}
	defer carFile.Close()

	// Create CAR reader
	cr, err := car.NewBlockReader(carFile)
	if err != nil {
		t.Fatalf("failed to create CAR reader: %v", err)
	}

	// Verify we have roots
	if len(cr.Roots) == 0 {
		t.Fatal("expected at least one root CID")
	}

	// Read all blocks and verify they exist
	blockCount := 0
	var foundRawBlock bool
	for {
		block, err := cr.Next()
		if err != nil {
			break
		}
		blockCount++

		// Check if this is a raw block (CIDv1 with Raw codec)
		if block.Cid().Version() == 1 && block.Cid().Type() == 0x55 {
			foundRawBlock = true
		}

		// Verify block has valid CID and data
		if block.Cid().String() == "" {
			t.Error("found block with empty CID")
		}
		if len(block.RawData()) == 0 {
			t.Error("found block with empty data")
		}
	}

	if blockCount == 0 {
		t.Error("expected at least one block in CAR file")
	}

	// For small files, we should have raw blocks
	if foundRawBlock {
		t.Logf("Successfully verified UnixFS structure with raw blocks")
	}

	// Verify result metadata
	if result.DataCID == "" {
		t.Error("expected non-empty DataCID")
	}
	if result.PieceCID == "" {
		t.Error("expected non-empty PieceCID")
	}

	t.Logf("Generated CAR with UnixFS structure: DataCID=%s, PieceCID=%s", result.DataCID, result.PieceCID)
}
