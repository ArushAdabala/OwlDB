package document

type Document struct {
	content     []byte
	metadata    metadata
	Collections []collection
}

type metadata struct {
	createdBy      string
	createdAt      int
	lastModifiedBy string
	lastModifiedAt int
}

type collection struct {
	documents []Document
}
