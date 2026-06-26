package core

type Index struct {
	Entries map[string]IndexEntry `json:"entries"`
}

type IndexEntry struct {
	Path string `json:"path"`
	Hash string `json:"hash"`
	Size int64  `json:"size"`
}
