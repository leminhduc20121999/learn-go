package example

import (
	"database/sql"
	"errors"
	"fmt"
)

var ErrUserNotFound = errors.New("user not found") // tự thêm

type User struct {
	ID   int
	Name string
}

// Store là "hợp đồng": ai có đủ method này thì dùng được làm kho dữ liệu.
type Store interface {
	GetByID(id int) (*User, error)
}

// Cách 1: lấy dữ liệu từ Postgres.
type PostgresUserRepository struct {
	db *sql.DB
}

func NewPostgresUserRepository(db *sql.DB) *PostgresUserRepository {
	return &PostgresUserRepository{db: db}
}

func (r *PostgresUserRepository) GetByID(id int) (*User, error) {
	row := r.db.QueryRow("SELECT id, name FROM users WHERE id = $1", id)

	var user User
	err := row.Scan(&user.ID, &user.Name)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// Cách 2: lấy dữ liệu từ bộ nhớ.
type InMemRepository struct {
	users []User
}

// Trong video hàm này chỉ "return nil, nil"; phần tìm kiếm là tự thêm.
func (r *InMemRepository) GetByID(id int) (*User, error) {
	for _, u := range r.users {
		if u.ID == id {
			return &u, nil
		}
	}

	return nil, ErrUserNotFound
}

// application chỉ biết interface Store, không biết Postgres hay bộ nhớ.
type application struct {
	store Store
}

func (app *application) printUser(id int) { // tự thêm
	user, err := app.store.GetByID(id)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Printf("User: %+v\n", *user)
}

func main() {
	inMemRep := &InMemRepository{users: []User{{ID: 1, Name: "Duc"}}}

	app := &application{
		store: inMemRep,
	}

	// Muốn dùng Postgres thì chỉ đổi đúng chỗ này:
	//   db, err := sql.Open("postgres", connStr)
	//   app := &application{store: NewPostgresUserRepository(db)}

	app.printUser(1)
	app.printUser(99)
}

// tự thêm: compiler kiểm tra cả hai struct đều thỏa mãn Store.
var (
	_ Store = (*PostgresUserRepository)(nil)
	_ Store = (*InMemRepository)(nil)
)
