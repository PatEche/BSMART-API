package store

import (
	"database/sql"

	"github.com/PatEche/BSMART-API/internal/model"
)

type Store interface {
	GetAll() ([]*model.Product, error)                             // Obtenemos todos los productos o sino un error
	GetByID(id int) (*model.Product, error)                        //Pasamos el id y devuelve el product que referencia a el id, sino devuelve error
	Create(product *model.Product) (*model.Product, error)         // Pasamos un product y retorna el product o sino error
	Update(id int, product *model.Product) (*model.Product, error) // Actualizamos un product por su id, retornamos el product o sino error
	Delete(id int) error                                           //Eliminamos el product por su id o sino error
}

type store struct {
	db *sql.DB
}

func New(db *sql.DB) Store {
	return &store{db: db}

}

func (s *store) GetAll() ([]*model.Product, error) {
	q := `SELECT id, name, description, price, stock, created_at, updated_at FROM products`

	rows, err := s.db.Query(q)
	if err != nil {
		return nil, err // Devuelve nil si no hay productos y mostramos el error
	}

	defer rows.Close() // Cerramos la conexion con la Data Base al final de la conexion

	var products []*model.Product
	for rows.Next() { // Iteramos sobre los resultados de rows
		b := &model.Product{} // Creo una instancia vacia en memoria y obtengo la dirección en memoria de esa estructura. "Devuelve un puntero"

		err := rows.Scan(&b.ID, &b.Name, &b.Description, &b.Price, &b.Stock, &b.Created_at, &b.Updated_at) // Obtengo la direccion de memoria de cada campo
		if err != nil {
			return nil, err
		}

		products = append(products, b)
	}

	return products, nil

}

func (s *store) GetByID(id int) (*model.Product, error) {
	q := `SELECT id,name,description,price,stock,created_at,updated_at FROM products WHERE ID = $`

	b := &model.Product{}
	err := s.db.QueryRow(q, id).Scan(&b.ID, &b.Name, &b.Description, &b.Price, &b.Stock, &b.Created_at, &b.Updated_at)
	if err != nil {
		return nil, err
	}

	return b, nil

}

func (s *store) Create(product *model.Product) (*model.Product, error) {
	q := `INSERT INTO TABLE products (name,description,price,stock,created_at,updated_at) VALUES($, $, $, $, $, $)`

	resp, err := s.db.Exec(q, product.Name, product.Description, product.Price, product.Stock, product.Created_at, product.Updated_at)
	if err != nil {
		return nil, err
	}

	id, err := resp.LastInsertId()
	if err != nil {
		return nil, err
	}

	product.ID = int(id) // Casteo el int64 a int

	return product, nil // devuelvo el product o nil

}

func (s *store) Update(id int, product *model.Product) (*model.Product, error) {

	q := `UPDATE products SET name = $, description = $, price = $, stock = $, created_at = $, updated_at = $ WHERE ID = $`

	_, err := s.db.Exec(q, product.Name, product.Description, product.Price, product.Stock, product.Created_at, product.Updated_at, id)
	if err != nil {
		return nil, err
	}

	product.ID = id
	return product, err
}

func (s *store) Delete(id int) error {

	q := `DELETE FROM products WHERE ID = $  `

	_, err := s.db.Exec(q, id)
	if err != nil {
		return err
	}

	return nil

}
