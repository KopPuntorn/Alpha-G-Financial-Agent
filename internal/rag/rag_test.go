package rag

import (
	"testing"
)

func TestChunkText_Empty(t *testing.T) {
	chunks := ChunkText("", 1000, 200)
	if len(chunks) != 0 {
		t.Errorf("expected 0 chunks for empty text, got %d", len(chunks))
	}
}

func TestChunkText_SingleChunk(t *testing.T) {
	text := "Hello world, this is a short text."
	chunks := ChunkText(text, 1000, 200)
	if len(chunks) != 1 {
		t.Errorf("expected 1 chunk, got %d", len(chunks))
	}
	if chunks[0] != text {
		t.Errorf("expected chunk to match original text")
	}
}

func TestChunkText_MultipleChunks(t *testing.T) {
	// Create text that is 2500 chars
	text := ""
	for i := 0; i < 250; i++ {
		text += "0123456789"
	}

	chunks := ChunkText(text, 1000, 200)

	if len(chunks) < 2 {
		t.Errorf("expected at least 2 chunks for 2500 char text with 1000 chunk size, got %d", len(chunks))
	}

	// Verify first chunk is at most chunkSize
	if len(chunks[0]) > 1000 {
		t.Errorf("first chunk exceeds chunk size: %d", len(chunks[0]))
	}
}

func TestChunkText_OverlapWorks(t *testing.T) {
	text := ""
	for i := 0; i < 200; i++ {
		text += "0123456789"
	}

	chunks := ChunkText(text, 1000, 200)

	if len(chunks) < 2 {
		t.Skipf("not enough chunks to test overlap")
	}

	// Last 200 chars of chunk 0 should equal first 200 chars of chunk 1
	suffix := chunks[0][len(chunks[0])-200:]
	prefix := chunks[1][:200]
	if suffix != prefix {
		t.Errorf("overlap not working correctly")
	}
}

func TestExtractTextFromPDF_InvalidPath(t *testing.T) {
	_, err := ExtractTextFromPDF("/nonexistent/file.pdf")
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}
