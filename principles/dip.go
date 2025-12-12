package principles

// Abstractions
type UserRepository interface {
	Create(user *User) error
	Delete(id int64) error
}

type OrderRepository interface {
	Create(order *Order) error
	Delete(id int64) error
}

// Models
type User struct {
	ID    int64
	Name  string
	Email string
}

type Order struct {
	ID     int64
	UserID int64
	Amount int64
}

// MySQL implementations
type MySQLUserRepository struct{}

func (r *MySQLUserRepository) Create(user *User) error {
	// db.Exec("INSERT INTO users ...")
	return nil
}

func (r *MySQLUserRepository) Delete(id int64) error {
	// db.Exec("DELETE FROM users WHERE id = ?", id)
	return nil
}

type MySQLOrderRepository struct{}

func (r *MySQLOrderRepository) Create(order *Order) error {
	// db.Exec("INSERT INTO orders ...")
	return nil
}

func (r *MySQLOrderRepository) Delete(id int64) error {
	// db.Exec("DELETE FROM orders WHERE id = ?", id)
	return nil
}

// PostgreSQL implementations
type PostgreSQLUserRepository struct{}

func (r *PostgreSQLUserRepository) Create(user *User) error {
	// db.Exec("INSERT INTO users ...")
	return nil
}

func (r *PostgreSQLUserRepository) Delete(id int64) error {
	// db.Exec("DELETE FROM users ...")
	return nil
}

type PostgreSQLOrderRepository struct{}

func (r *PostgreSQLOrderRepository) Create(order *Order) error {
	// db.Exec("INSERT INTO orders ...")
	return nil
}

func (r *PostgreSQLOrderRepository) Delete(id int64) error {
	// db.Exec("DELETE FROM orders ...")
	return nil
}

// Services depend on abstractions
type UserService struct {
	repo UserRepository
}

func (s *UserService) Register(name, email string) error {
	user := &User{Name: name, Email: email}
	return s.repo.Create(user)
}

func (s *UserService) Remove(id int64) error {
	return s.repo.Delete(id)
}

type OrderService struct {
	repo OrderRepository
}

func (s *OrderService) Place(userID, amount int64) error {
	order := &Order{UserID: userID, Amount: amount}
	return s.repo.Create(order)
}

func (s *OrderService) Cancel(id int64) error {
	return s.repo.Delete(id)
}

func RunDIP() {
	// using mysql
	userService := &UserService{repo: &MySQLUserRepository{}}
	orderService := &OrderService{repo: &MySQLOrderRepository{}}

	userService.Register("John", "john@example.com")
	orderService.Place(1, 1000)

	// swapping to postgre
	userService = &UserService{repo: &PostgreSQLUserRepository{}}
	orderService = &OrderService{repo: &PostgreSQLOrderRepository{}}

	userService.Register("John", "john@example.com")
	orderService.Place(1, 1000)
}
