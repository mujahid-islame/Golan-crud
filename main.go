// package main

// import (
// 	"encoding/json"
// 	"fmt"
// 	"net/http"
// )

// func helloHandler(w http.ResponseWriter, r *http.Request) {
// 	fmt.Fprintln(w, "Hi I am Hello Handler")
// }

// func aboutHandler(w http.ResponseWriter, r *http.Request) {
// 	fmt.Fprintln(w, "Hi I am Mujahid Islam I am a coder I am a Student I am a flutter developer")
// }

// func getProduct(w http.ResponseWriter, r *http.Request) {
// 	if r.Method != http.MethodGet {
// 		http.Error(w,
// 			"Please give me a get request", 400)
// 		return
// 	}
// 	w.Header().Set("Content-Type", "application/json")
// 	json.NewEncoder(w).Encode(ProductList)
// }

// var ProductList []Product

// type Product struct {
// 	Id          string
// 	Title       string
// 	Description string
// 	Price       int
// 	ImgUrl      string
// }

// func main() {
// 	// fmt.Println("Hello world")
// 	mux := http.NewServeMux()
// 	mux.HandleFunc("/hello", helloHandler)
// 	mux.HandleFunc("/about", aboutHandler)
// 	mux.HandleFunc("/product", getProduct)
// 	err := http.ListenAndServe(":3000", mux)
// 	if err != nil {
// 		fmt.Println("The server Error is : ", err)
// 	}
// }

// func init() {
// 	pd1 := Product{
// 		Id:    "1",
// 		Title: "Orange",
// 		Description: `- High in Vitamin C for better immunity
// - Naturally sweet with a citrus tang
// - Keeps the body hydrated and refreshed
// - Packed with antioxidants
// - Bright, juicy, and flavorful segments`,
// 		Price:  200,
// 		ImgUrl: "https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcSvUJRnR4RUFx1boyLtdZGQQ92Q_QfsT8zvCUn6uO4VJw&s",
// 	}

// 	pd2 := Product{
// 		Id:    "2",
// 		Title: "apple",
// 		Description: `- High in antioxidants
// - Crisp red skin
// - Good for heart health
// - Helps with digestion
// - Sweet and juicy flavor`,
// 		Price:  250,
// 		ImgUrl: "https://upload.wikimedia.org/wikipedia/commons/1/15/Red_Apple.jpg",
// 	}

// 	pd3 := Product{
// 		Id:    "3",
// 		Title: "banana",
// 		Description: `- Great energy booster
// - Rich in potassium
// - Easy to digest
// - Soft and sweet
// - Ideal for athletes`,
// 		Price:  120,
// 		ImgUrl: "https://upload.wikimedia.org/wikipedia/commons/8/8a/Banana-Single.jpg",
// 	}

// 	pd4 := Product{
// 		Id:    "4",
// 		Title: "mango",
// 		Description: `- Known as the king of fruits
// - Bright yellow flesh
// - Extremely sweet taste
// - High in Vitamin A
// - Perfect with milkshakes`,
// 		Price:  300,
// 		ImgUrl: "https://upload.wikimedia.org/wikipedia/commons/9/90/Hapus_Mango.jpg",
// 	}

// 	pd5 := Product{
// 		Id:    "5",
// 		Title: "grape",
// 		Description: `- Small round shape
// - Seedless green variety
// - High in antioxidants
// - Good for skin health
// - Sweet and juicy`,
// 		Price:  220,
// 		ImgUrl: "https://upload.wikimedia.org/wikipedia/commons/1/10/Table_grapes_on_white.jpg",
// 	}

// 	pd6 := Product{
// 		Id:    "6",
// 		Title: "pineapple",
// 		Description: `- Rich in Vitamin C
// - Contains digestive enzymes
// - Sweet and tangy flavor
// - Popular for juice
// - Spiky outer skin`,
// 		Price:  180,
// 		ImgUrl: "https://upload.wikimedia.org/wikipedia/commons/c/cb/Pineapple_and_cross_section.jpg",
// 	}

// 	pd7 := Product{
// 		Id:    "7",
// 		Title: "strawberry",
// 		Description: `- Bright red color
// - Heart-shaped fruit
// - Sweet and slightly tangy
// - Full of antioxidants
// - Common in desserts`,
// 		Price:  350,
// 		ImgUrl: "https://upload.wikimedia.org/wikipedia/commons/2/29/PerfectStrawberry.jpg",
// 	}

// 	pd8 := Product{
// 		Id:    "8",
// 		Title: "watermelon",
// 		Description: `- High water content
// - Deep red interior
// - Refreshing in summer
// - Rich in vitamins A and C
// - Sweet and hydrating`,
// 		Price:  400,
// 		ImgUrl: "https://upload.wikimedia.org/wikipedia/commons/e/ee/Watermelon_cross_BNC.jpg",
// 	}

// 	pd9 := Product{
// 		Id:    "9",
// 		Title: "papaya",
// 		Description: `- Helps digestion
// - Soft and sweet taste
// - Rich in Vitamin A
// - Improves skin glow
// - Easily available fruit`,
// 		Price:  150,
// 		ImgUrl: "https://upload.wikimedia.org/wikipedia/commons/5/55/Papaya_cross_section_BNC.jpg",
// 	}

// 	pd10 := Product{
// 		Id:    "10",
// 		Title: "dragon fruit",
// 		Description: `- Attractive pink skin
// - White flesh with black seeds
// - Mild sweet flavor
// - Suitable for diabetics
// - Supports digestion`,
// 		Price:  500,
// 		ImgUrl: "https://upload.wikimedia.org/wikipedia/commons/e/e1/Pitaya_cross_section.jpg",
// 	}

// 	pd11 := Product{
// 		Id:    "11",
// 		Title: "kiwi",
// 		Description: `- Brown fuzzy skin
// - Bright green interior
// - High in Vitamin C
// - Sweet-tart flavor
// - Good for diet plans`,
// 		Price:  280,
// 		ImgUrl: "https://upload.wikimedia.org/wikipedia/commons/d/d3/Kiwi_aka.jpg",
// 	}

//		ProductList = append(ProductList,
//			pd1, pd2, pd3, pd4, pd5, pd6, pd7, pd8, pd9, pd10, pd11)
//	}
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type Product struct {
	Id          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Price       int    `json:"price"`
	ImgUrl      string `json:"imgUrl"`
}

var (
	ProductList []Product
	idCounter   = 2 // initial ID counter (already have 2 products)
	mu          sync.Mutex
)

func main() {
	initProducts()

	mux := http.NewServeMux()
	mux.Handle("/product", CORSMiddleware(http.HandlerFunc(productHandler)))
	mux.Handle("/product/", CORSMiddleware(http.HandlerFunc(productByIDHandler)))

	fmt.Println("Server running at :3000")
	http.ListenAndServe(":3000", mux)
}

// Initialize product list
func initProducts() {
	ProductList = []Product{
		{
			Id:    "1",
			Title: "Orange",
			Description: `- High in Vitamin C
- Sweet & tangy
- Hydrating
- Packed with antioxidants
- Juicy and fresh`,
			Price:  200,
			ImgUrl: "https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcSvUJRnR4RUFx1boyLtdZGQQ92Q_QfsT8zvCUn6uO4VJw&s",
		},
		{
			Id:    "2",
			Title: "Apple",
			Description: `- Crisp & sweet
- Rich in antioxidants
- Good for heart
- Helps digestion
- Red and juicy`,
			Price:  250,
			ImgUrl: "https://upload.wikimedia.org/wikipedia/commons/1/15/Red_Apple.jpg",
		},
	}
}

// CORS middleware
func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Content-Type", "application/json")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// Handler for /product
func productHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		json.NewEncoder(w).Encode(ProductList)
	case http.MethodPost:
		var newProduct Product
		err := json.NewDecoder(r.Body).Decode(&newProduct)
		if err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		// Validation
		if newProduct.Title == "" || newProduct.Price <= 0 {
			http.Error(w, "Title and Price are required", http.StatusBadRequest)
			return
		}
		// Auto ID
		mu.Lock()
		idCounter++
		newProduct.Id = strconv.Itoa(idCounter)
		ProductList = append(ProductList, newProduct)
		mu.Unlock()

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(newProduct)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// Handler for /product/{id}
func productByIDHandler(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/product/")
	found := -1
	for i, p := range ProductList {
		if p.Id == id {
			found = i
			break
		}
	}

	switch r.Method {
	case http.MethodGet:
		if found == -1 {
			http.Error(w, "Product not found", http.StatusNotFound)
			return
		}
		json.NewEncoder(w).Encode(ProductList[found])
	case http.MethodPut:
		if found == -1 {
			http.Error(w, "Product not found", http.StatusNotFound)
			return
		}
		var updated Product
		err := json.NewDecoder(r.Body).Decode(&updated)
		if err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		// Validation
		if updated.Title == "" || updated.Price <= 0 {
			http.Error(w, "Title and Price are required", http.StatusBadRequest)
			return
		}
		updated.Id = id
		ProductList[found] = updated
		json.NewEncoder(w).Encode(updated)
	case http.MethodDelete:
		if found == -1 {
			http.Error(w, "Product not found", http.StatusNotFound)
			return
		}
		ProductList = append(ProductList[:found], ProductList[found+1:]...)
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
