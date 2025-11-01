package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/data-preservation-programs/singularity/pack/daggen"
	"github.com/data-preservation-programs/singularity/pack/packutil"
	commcid "github.com/filecoin-project/go-fil-commcid"
	commp "github.com/filecoin-project/go-fil-commp-hashhash"
	blocks "github.com/ipfs/go-block-format"
	"github.com/ipfs/go-cid"
	format "github.com/ipfs/go-ipld-format"
	"github.com/minio/sha256-simd"
	"github.com/multiformats/go-multihash"
)

// CARResult contains the metadata about the generated CAR file
type CARResult struct {
	PieceCID  string
	PieceSize uint64
	DataCID   string
	FileSize  int64
}

// generateCAR creates a CAR file from a source file or directory
func generateCAR(ctx context.Context, sourcePath string, outputPath string, targetPieceSize int64, generateDAG bool) (*CARResult, error) {
	// Verify source exists
	sourceInfo, err := os.Stat(sourcePath)
	if err != nil {
		return nil, fmt.Errorf("source path error: %w", err)
	}

	// Build blocks from source
	var allBlocks []blocks.Block
	var rootCID cid.Cid

	if sourceInfo.IsDir() {
		allBlocks, rootCID, err = buildDirectoryBlocks(ctx, sourcePath)
	} else {
		allBlocks, rootCID, err = buildFileBlocks(ctx, sourcePath)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to build blocks: %w", err)
	}

	// Create output file
	outFile, err := os.Create(outputPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create output file: %w", err)
	}
	defer outFile.Close()

	// Initialize CommP calculator
	commpCalc := &commp.Calc{}

	// Create a writer that writes to both file and CommP calculator
	multiWriter := io.MultiWriter(outFile, commpCalc)

	// Write CAR header using Singularity's packutil
	_, err = packutil.WriteCarHeader(multiWriter, rootCID)
	if err != nil {
		return nil, fmt.Errorf("failed to write CAR header: %w", err)
	}

	// Write blocks using Singularity's packutil
	for _, block := range allBlocks {
		_, err := packutil.WriteCarBlock(multiWriter, block)
		if err != nil {
			return nil, fmt.Errorf("failed to write block: %w", err)
		}
	}

	// Calculate piece commitment using Singularity's GetCommp
	pieceCID, pieceSize, err := getCommpFromCalc(commpCalc, uint64(targetPieceSize))
	if err != nil {
		return nil, fmt.Errorf("failed to calculate piece commitment: %w", err)
	}

	// Get file size
	fileInfo, err := os.Stat(outputPath)
	if err != nil {
		return nil, fmt.Errorf("failed to stat output file: %w", err)
	}

	return &CARResult{
		PieceCID:  pieceCID.String(),
		PieceSize: pieceSize,
		DataCID:   rootCID.String(),
		FileSize:  fileInfo.Size(),
	}, nil
}

// buildFileBlocks creates UnixFS blocks for a single file
func buildFileBlocks(ctx context.Context, filePath string) ([]blocks.Block, cid.Cid, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, cid.Undef, fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	fileInfo, err := file.Stat()
	if err != nil {
		return nil, cid.Undef, fmt.Errorf("failed to stat file: %w", err)
	}

	// For empty files, use the empty file CID
	if fileInfo.Size() == 0 {
		block, err := blocks.NewBlockWithCid([]byte{}, packutil.EmptyFileCid)
		if err != nil {
			return nil, cid.Undef, fmt.Errorf("failed to create empty block: %w", err)
		}
		return []blocks.Block{block}, packutil.EmptyFileCid, nil
	}

	// Read file in chunks and create raw blocks
	var allBlocks []blocks.Block
	var links []format.Link
	buf := make([]byte, packutil.ChunkSize)

	for {
		n, err := file.Read(buf)
		if n > 0 {
			// Hash the chunk
			hasher := sha256.New()
			hasher.Write(buf[:n])
			sum := hasher.Sum(nil)

			mh, err := multihash.Encode(sum, multihash.SHA2_256)
			if err != nil {
				return nil, cid.Undef, fmt.Errorf("failed to hash chunk: %w", err)
			}

			chunkCID := cid.NewCidV1(cid.Raw, mh)
			block, err := blocks.NewBlockWithCid(buf[:n], chunkCID)
			if err != nil {
				return nil, cid.Undef, fmt.Errorf("failed to create block: %w", err)
			}

			allBlocks = append(allBlocks, block)
			links = append(links, format.Link{
				Cid:  chunkCID,
				Size: uint64(n),
			})
		}

		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, cid.Undef, fmt.Errorf("failed to read file: %w", err)
		}
	}

	// If single chunk, return just that block
	if len(links) == 1 {
		return allBlocks, links[0].Cid, nil
	}

	// Multiple chunks: create UnixFS parent nodes
	parentBlocks, rootNode, err := packutil.AssembleFileFromLinks(links)
	if err != nil {
		return nil, cid.Undef, fmt.Errorf("failed to assemble file from links: %w", err)
	}

	allBlocks = append(allBlocks, parentBlocks...)
	return allBlocks, rootNode.Cid(), nil
}

// buildDirectoryBlocks creates UnixFS directory blocks for a directory
func buildDirectoryBlocks(ctx context.Context, dirPath string) ([]blocks.Block, cid.Cid, error) {
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, cid.Undef, fmt.Errorf("failed to read directory: %w", err)
	}

	if len(entries) == 0 {
		return nil, cid.Undef, fmt.Errorf("directory is empty: no files to pack")
	}

	var allBlocks []blocks.Block
	dirData := daggen.NewDirectoryData()

	// Process each entry
	for _, entry := range entries {
		entryPath := filepath.Join(dirPath, entry.Name())

		if entry.IsDir() {
			// Recursively process subdirectory
			subBlocks, subCID, err := buildDirectoryBlocks(ctx, entryPath)
			if err != nil {
				return nil, cid.Undef, fmt.Errorf("failed to process directory %s: %w", entry.Name(), err)
			}
			allBlocks = append(allBlocks, subBlocks...)

			// Calculate size of subdirectory
			subSize := uint64(0)
			for _, blk := range subBlocks {
				subSize += uint64(len(blk.RawData()))
			}

			// Add subdirectory to current directory
			err = dirData.AddFile(ctx, entry.Name(), subCID, subSize)
			if err != nil {
				return nil, cid.Undef, fmt.Errorf("failed to add subdirectory to directory: %w", err)
			}

			// Add subdirectory blocks to directory data
			dirData.AddBlocks(ctx, subBlocks)
		} else {
			// Process file
			fileBlocks, fileCID, err := buildFileBlocks(ctx, entryPath)
			if err != nil {
				return nil, cid.Undef, fmt.Errorf("failed to process file %s: %w", entry.Name(), err)
			}
			allBlocks = append(allBlocks, fileBlocks...)

			// Get file size
			fileInfo, err := os.Stat(entryPath)
			if err != nil {
				return nil, cid.Undef, fmt.Errorf("failed to stat file %s: %w", entry.Name(), err)
			}

			// Add file to directory
			err = dirData.AddFile(ctx, entry.Name(), fileCID, uint64(fileInfo.Size()))
			if err != nil {
				return nil, cid.Undef, fmt.Errorf("failed to add file to directory: %w", err)
			}

			// Add file blocks to directory data
			dirData.AddBlocks(ctx, fileBlocks)
		}
	}

	// Get the directory node
	dirNode, err := dirData.Node()
	if err != nil {
		return nil, cid.Undef, fmt.Errorf("failed to get directory node: %w", err)
	}

	// Create block for directory node
	dirBlock, err := blocks.NewBlockWithCid(dirNode.RawData(), dirNode.Cid())
	if err != nil {
		return nil, cid.Undef, fmt.Errorf("failed to create directory block: %w", err)
	}

	allBlocks = append(allBlocks, dirBlock)

	return allBlocks, dirNode.Cid(), nil
}

// getCommpFromCalc is a wrapper around Singularity's pack.GetCommp
// that calculates the piece commitment with proper padding
func getCommpFromCalc(calc *commp.Calc, targetPieceSize uint64) (cid.Cid, uint64, error) {
	rawCommp, rawPieceSize, err := calc.Digest()
	if err != nil {
		return cid.Undef, 0, fmt.Errorf("failed to calculate CommP: %w", err)
	}

	// Pad to target piece size if needed
	pieceSize := rawPieceSize
	if rawPieceSize < targetPieceSize {
		rawCommp, err = commp.PadCommP(rawCommp, rawPieceSize, targetPieceSize)
		if err != nil {
			return cid.Undef, 0, fmt.Errorf("failed to pad CommP: %w", err)
		}
		pieceSize = targetPieceSize
	}

	// Convert to CID
	pieceCID, err := commcid.DataCommitmentV1ToCID(rawCommp)
	if err != nil {
		return cid.Undef, 0, fmt.Errorf("failed to create piece CID: %w", err)
	}

	return pieceCID, pieceSize, nil
}
