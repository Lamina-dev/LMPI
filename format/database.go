package format

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

func init() {
	var err error
	
	// 从环境变量获取数据库连接信息
	dbUser := os.Getenv("DB_USER")
	if dbUser == "" {
		dbUser = "lmpi_user"
	}
	
	dbPassword := os.Getenv("DB_PASSWORD")
	if dbPassword == "" {
		dbPassword = "lmpi_password"
	}
	
	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		dbHost = "localhost"
	}
	
	dbPort := os.Getenv("DB_PORT")
	if dbPort == "" {
		dbPort = "3306"
	}
	
	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "lmpi_db"
	}
	
	// 构建MySQL连接字符串
	dsn := dbUser + ":" + dbPassword + "@tcp(" + dbHost + ":" + dbPort + ")/" + dbName
	
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	
	// 设置连接池参数
	db.SetMaxOpenConns(25)  // 最大打开连接数
	db.SetMaxIdleConns(25)  // 最大空闲连接数
	db.SetConnMaxLifetime(0) // 连接可重用，不设置超时
	
	// 测试连接
	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}

	// 创建包表
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS packages (
			name VARCHAR(255) PRIMARY KEY,
			latest_version VARCHAR(50),
			author_name VARCHAR(100),
			author_email VARCHAR(100),
			author_certificate TEXT,
			license VARCHAR(50),
			description TEXT,
			readme TEXT
		)
	`)
	if err != nil {
		log.Fatal(err)
	}

	// 创建版本表
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS versions (
			id INT AUTO_INCREMENT PRIMARY KEY,
			package_name VARCHAR(255),
			version VARCHAR(50),
			author_name VARCHAR(100),
			author_email VARCHAR(100),
			author_certificate TEXT,
			license VARCHAR(50),
			description TEXT,
			readme TEXT,
			INDEX idx_package_version (package_name, version),
			FOREIGN KEY (package_name) REFERENCES packages(name) ON DELETE CASCADE
		)
	`)
	if err != nil {
		log.Fatal(err)
	}

	// 创建元数据表
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS meta (
			id INT AUTO_INCREMENT PRIMARY KEY,
			version_id INT,
			storage_type VARCHAR(50),
			storage_location VARCHAR(255),
			hash VARCHAR(255),
			signature TEXT,
			FOREIGN KEY (version_id) REFERENCES versions(id) ON DELETE CASCADE
		)
	`)
	if err != nil {
		log.Fatal(err)
	}
}

func (p *Package) Put() error {
	// 使用连接池中的连接直接执行操作，不使用事务
	stmt, err := db.Prepare(`
		INSERT INTO packages 
		(name, latest_version, author_name, author_email, author_certificate, license, description, readme) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
		latest_version = VALUES(latest_version),
		author_name = VALUES(author_name),
		author_email = VALUES(author_email),
		author_certificate = VALUES(author_certificate),
		license = VALUES(license),
		description = VALUES(description),
		readme = VALUES(readme)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(
		p.Name,
		p.LatestVersion,
		p.Author.Name,
		p.Author.Email,
		p.Author.Certificate,
		p.License,
		p.Description,
		p.Readme,
	)
	return err
}

func (p *Package) Get() error {
	stmt, err := db.Prepare(`
		SELECT name, latest_version, author_name, author_email, author_certificate, license, description, readme
		FROM packages WHERE name = ?
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	
	row := stmt.QueryRow(p.Name)

	err = row.Scan(
		&p.Name,
		&p.LatestVersion,
		&p.Author.Name,
		&p.Author.Email,
		&p.Author.Certificate,
		&p.License,
		&p.Description,
		&p.Readme,
	)
	return err
}

func (p *Package) Delete() error {
	stmt, err := db.Prepare("DELETE FROM packages WHERE name = ?")
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(p.Name)
	return err
}

func (v *Version) Put() error {
	// 在事务中执行所有操作以确保一致性
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tx.Rollback()
		} else {
			tx.Commit()
		}
	}()

	// 插入版本信息
	stmt, err := tx.Prepare(`
		INSERT INTO versions 
		(package_name, version, author_name, author_email, author_certificate, license, description, readme) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
		author_name = VALUES(author_name),
		author_email = VALUES(author_email),
		author_certificate = VALUES(author_certificate),
		license = VALUES(license),
		description = VALUES(description),
		readme = VALUES(readme)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	res, err := stmt.Exec(
		v.Name,
		v.Version,
		v.Author.Name,
		v.Author.Email,
		v.Author.Certificate,
		v.License,
		v.Description,
		v.Readme,
	)
	if err != nil {
		return err
	}

	lastId, err := res.LastInsertId()
	if err != nil {
		return err
	}

	// 如果没有插入新记录，则需要获取现有记录的ID
	if lastId == 0 {
		selectStmt, err := tx.Prepare("SELECT id FROM versions WHERE package_name = ? AND version = ?")
		if err != nil {
			return err
		}
		defer selectStmt.Close()
		
		row := selectStmt.QueryRow(v.Name, v.Version)
		err = row.Scan(&lastId)
		if err != nil {
			return err
		}
	}

	// 删除现有的元数据
	deleteStmt, err := tx.Prepare("DELETE FROM meta WHERE version_id = ?")
	if err != nil {
		return err
	}
	defer deleteStmt.Close()
	
	_, err = deleteStmt.Exec(lastId)
	if err != nil {
		return err
	}

	// 插入新的元数据
	insertMetaStmt, err := tx.Prepare(`
		INSERT INTO meta 
		(version_id, storage_type, storage_location, hash, signature) 
		VALUES (?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer insertMetaStmt.Close()
	
	for _, meta := range v.Meta {
		_, err = insertMetaStmt.Exec(
			lastId,
			meta.StorageType,
			meta.StorageLocation,
			meta.Hash,
			meta.Signature,
		)
		if err != nil {
			return err
		}
	}

	return nil
}

func (v *Version) Get() error {
	// 获取版本信息
	stmt, err := db.Prepare(`
		SELECT id, package_name, version, author_name, author_email, author_certificate, license, description, readme
		FROM versions WHERE package_name = ? AND version = ?
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	
	var versionId int64
	row := stmt.QueryRow(v.Name, v.Version)

	err = row.Scan(
		&versionId,
		&v.Name,
		&v.Version,
		&v.Author.Name,
		&v.Author.Email,
		&v.Author.Certificate,
		&v.License,
		&v.Description,
		&v.Readme,
	)
	if err != nil {
		return err
	}

	// 获取关联的元数据
	metaStmt, err := db.Prepare(`
		SELECT storage_type, storage_location, hash, signature
		FROM meta WHERE version_id = ?
	`)
	if err != nil {
		return err
	}
	defer metaStmt.Close()
	
	metaRows, err := metaStmt.Query(versionId)
	if err != nil {
		return err
	}
	defer metaRows.Close()
	
	for metaRows.Next() {
		var meta Meta
		err := metaRows.Scan(
			&meta.StorageType,
			&meta.StorageLocation,
			&meta.Hash,
			&meta.Signature,
		)
		if err != nil {
			return err
		}
		v.Meta = append(v.Meta, meta)
	}

	return metaRows.Err()
}

func (v *Version) Delete() error {
	stmt, err := db.Prepare("DELETE FROM versions WHERE package_name = ? AND version = ?")
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(v.Name, v.Version)
	return err
}