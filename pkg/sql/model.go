package sqlmodel

import (
	"database/sql"
	"fmt"
	"html/template"
	"os"
	"time"

	"github.com/go-sql-driver/mysql"
)

type Card struct {
	ID           int
	ImgPath      string
	Header       string
	Content      template.HTML
	CreationDate time.Time
}

type SQLmodel struct {
	db *sql.DB
}

const (
	//Init
	initQuery = `CREATE TABLE IF NOT EXISTS articles (
		ID INT PRIMARY KEY AUTO_INCREMENT NOT NULL,
		ImgPath VARCHAR(100) NOT NULL,
		Header VARCHAR(200) NOT NULL,
		Content LONGTEXT NOT NULL,
		Creationdate DATETIME NOT NULL);`
	userTableCreateQuery = `CREATE TABLE IF NOT EXISTS users (ID INT PRIMARY KEY AUTO_INCREMENT NOT NULL,
		Username VARCHAR(20) NOT NULL,
		Password VARCHAR(255) NOT NULL);`
	defaultUserCreateQuery = "INSERT INTO users (Username, Password) VALUES (?,md5(?));"

	//Edit
	appendQuery = `INSERT INTO articles (ImgPath,Header,Content,Creationdate)
	VALUES(?,?,?, NOW());`
	update = `UPDATE articles
	SET ImgPath = ?, Header = ?, Content = ?
	WHERE ID = ?;`
	deleteQuery = `DELETE FROM articles WHERE ID = ?;`

	//Query
	manyQuery       = `SELECT ID, ImgPath, Header, Content, Creationdate FROM articles ORDER BY creationdate DESC LIMIT ?, ?;`
	oneQuery        = `SELECT ID, ImgPath, Header, Content, Creationdate FROM articles WHERE Id = ?`
	checkUserQuery  = `SELECT ID FROM users WHERE Username = ? AND Password = md5(?);`
	rowsCountQuery  = `SELECT COUNT(*) FROM articles;`
	usersCountQuery = "SELECT COUNT(*) FROM users;"

	//Users
	ChangePasswordQuery = `UPDATE users
	SET Password = md5(?) WHERE Username = ?;`
)

func NewSQLmodel() (*SQLmodel, error) {
	cfg := mysql.Config{
		User:                 os.Getenv("DBUSER"),
		Passwd:               os.Getenv("DBPASS"),
		Net:                  "tcp",
		Addr:                 os.Getenv("DBADDR"),
		DBName:               "webapp",
		AllowNativePasswords: true,
		ParseTime:            true,
	}
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return nil, err
	}
	err = db.Ping()
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(initQuery); err != nil {
		return nil, err
	}
	//USERS SETUP
	if _, err := db.Exec(userTableCreateQuery); err != nil {
		return nil, err
	}
	var num int
	if err := db.QueryRow(usersCountQuery).Scan(&num); err != nil {
		return nil, err
	}
	if num < 1 {
		fmt.Println("No users were found. Creating a new user with these credentials\nLogin: admin\nPassword: admin")
		if _, err := db.Exec(defaultUserCreateQuery, "admin", "admin"); err != nil {
			return nil, err
		}
	}

	return &SQLmodel{db}, nil
}

func (s *SQLmodel) Disconnect() error {
	return s.db.Close()
}

func (s *SQLmodel) GetLatestArticles(offset, count int) ([]*Card, error) {
	rowsC, err := s.GetCountOfRows()
	if err != nil {
		return nil, err
	}
	if offset > rowsC {
		return nil, sql.ErrNoRows
	}
	cards := make([]*Card, 0, count)
	rows, err := s.db.Query(manyQuery, offset, count)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		card := &Card{}
		err = rows.Scan(&card.ID, &card.ImgPath, &card.Header, &card.Content, &card.CreationDate)
		if err != nil {
			return nil, err
		}
		cards = append(cards, card)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return cards, nil
}

func (s *SQLmodel) AppendEntry(imgPath, header, content string) (int, error) {
	result, err := s.db.Exec(appendQuery, imgPath, header, content)
	if err != nil {
		return 0, err
	}
	lastID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(lastID), nil
}

func (s *SQLmodel) Edit(id int, imgPath, header, content string) error {
	_, err := s.db.Exec(update, imgPath, header, content, id)
	if err != nil {
		return err
	}
	return nil
}

func (s *SQLmodel) QueryArticle(id int) (*Card, error) {
	card := &Card{}
	if err := s.db.QueryRow(oneQuery, id).Scan(&card.ID, &card.ImgPath, &card.Header, &card.Content, &card.CreationDate); err != nil {
		return nil, err
	}
	return card, nil
}

func (s *SQLmodel) DeleteArticle(id int) error {
	_, err := s.db.Exec(deleteQuery, id)
	if err != nil {
		return err
	}
	return nil
}

func (s *SQLmodel) ValidUser(username, password string) error {
	err := s.db.QueryRow(checkUserQuery, username, password).Scan(new(int))
	if err != nil {
		return err
	}
	return nil
}

func (s *SQLmodel) GetCountOfRows() (int, error) {
	i := new(int)
	if err := s.db.QueryRow(rowsCountQuery).Scan(i); err != nil {
		return 0, err
	}
	return *i, nil
}

func (s *SQLmodel) ChangePassword(newPassword string) error {
	_, err := s.db.Exec(ChangePasswordQuery, newPassword, "admin")
	if err != nil {
		return err
	}
	return nil
}
