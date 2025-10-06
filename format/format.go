package format

type Package struct {
	ID            int64    `db:"id" json:"_id"`
	Name          string   `db:"name" json:"name"`
	LatestVersion string   `db:"latest_version" json:"latest_version"`
	Author        Author   `db:"author" json:"author"`
	License       string   `db:"license" json:"license"`
	Description   string   `db:"description" json:"description"`
	Readme        string   `db:"readme" json:"readme"`
	Keywords      []string `db:"keywords" json:"keywords"`
	Versions      []string `db:"versions" json:"versions"`
	Users         []string `db:"users" json:"users"`
}

type Version struct {
	ID int64 `db:"id" json:"_id"`

	Name        string   `db:"name" json:"name"`
	Version     string   `db:"version" json:"version"`
	Author      Author   `db:"author" json:"author"`
	License     string   `db:"license" json:"license"`
	Description string   `db:"description" json:"description"`
	Readme      string   `db:"readme" json:"readme"`
	Keywords    []string `db:"keywords" json:"keywords"`
	Deps        []string `db:"deps" json:"deps"`
	Meta        []Meta   `db:"meta" json:"meta"`
}

type Meta struct {
	StorageType     string `db:"storage_type" json:"storage_type"`
	StorageLocation string `db:"storage_location" json:"storage_location"`
	Hash            string `db:"hash" json:"hash"`
	Signature       string `db:"signature" json:"signature"`
}

type Author struct {
	Name        string `db:"name" json:"name"`
	Email       string `db:"email" json:"email"`
	Certificate string `db:"certificate" json:"certificate"`
}
