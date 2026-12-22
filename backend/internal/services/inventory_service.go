package services

import (
	"errors"
	"strings"

	"k-mate-backend/internal/dto"
	"k-mate-backend/internal/models"
	"k-mate-backend/internal/repository"

	"github.com/shopspring/decimal"
)

// InventoryService handles inventory business logic
type InventoryService struct {
	productRepo *repository.ProductRepository
}

// NewInventoryService creates a new InventoryService instance
func NewInventoryService(productRepo *repository.ProductRepository) *InventoryService {
	return &InventoryService{
		productRepo: productRepo,
	}
}

// CreateProduct creates a new product with its unit variants
func (s *InventoryService) CreateProduct(req *dto.CreateProductRequest) (*models.Product, error) {
	// 1. Validate base unit and units
	trimmedBaseUnit := strings.TrimSpace(req.BaseUnit)
	if trimmedBaseUnit == "" {
		return nil, errors.New("satuan dasar (base_unit) wajib diisi")
	}

	if len(req.Units) == 0 {
		return nil, errors.New("minimal harus ada 1 satuan/unit")
	}

	seenNames := make(map[string]bool)
	units := make([]models.ProductUnit, len(req.Units))
	for i, unit := range req.Units {
		if unit.ConversionFactor <= 0 {
			return nil, errors.New("conversion_factor harus lebih dari 0")
		}
		if unit.BuyPrice.LessThan(decimal.Zero) {
			return nil, errors.New("buy_price tidak boleh negatif")
		}
		if unit.SellPrice.LessThan(decimal.Zero) {
			return nil, errors.New("sell_price tidak boleh negatif")
		}

		var unitName string
		if unit.ConversionFactor == 1 {
			unitName = trimmedBaseUnit
		} else {
			unitName = strings.TrimSpace(unit.UnitName)
			if unitName == "" {
				return nil, errors.New("nama satuan wajib diisi")
			}
		}

		key := strings.ToLower(unitName)
		if seenNames[key] {
			return nil, errors.New("nama satuan tidak boleh duplikat dalam satu produk")
		}
		seenNames[key] = true

		units[i] = models.ProductUnit{
			UnitName:         unitName,
			ConversionFactor: unit.ConversionFactor,
			BuyPrice:         unit.BuyPrice,
			SellPrice:        unit.SellPrice,
		}
	}

	// 2. Create product model
	product := &models.Product{
		ProductCode:   req.ProductCode,
		Name:          strings.TrimSpace(req.Name),
		BaseUnit:      trimmedBaseUnit,
		StockQty:      req.StockQty,
		MinStockAlert: req.MinStockAlert,
		ImagePath:     req.ImagePath,
	}

	// Set default min stock alert
	if product.MinStockAlert == 0 {
		product.MinStockAlert = 10
	}

	// 3. Save to database with transaction
	if err := s.productRepo.CreateProductWithUnits(product, units); err != nil {
		return nil, errors.New("gagal menyimpan produk: " + err.Error())
	}

	return product, nil
}

// GetAllProducts retrieves all products
func (s *InventoryService) GetAllProducts() ([]models.Product, error) {
	return s.productRepo.FindAll()
}

// GetProductsPaginated retrieves products with pagination
func (s *InventoryService) GetProductsPaginated(page, limit int) ([]models.Product, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return s.productRepo.FindAllPaginated(page, limit)
}

// GetProductByID retrieves a product by ID
func (s *InventoryService) GetProductByID(id int) (*models.Product, error) {
	product, err := s.productRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("produk tidak ditemukan")
	}
	return product, nil
}

// SearchProducts searches products by name
func (s *InventoryService) SearchProducts(name string) ([]models.Product, error) {
	return s.productRepo.FindByName(name)
}

// UpdateProduct updates a product
func (s *InventoryService) UpdateProduct(id int, req *dto.UpdateProductRequest) (*models.Product, error) {
	// 1. Find existing product with units
	product, err := s.productRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("produk tidak ditemukan")
	}

	// 2. Apply product field updates in memory first
	trimmedName := strings.TrimSpace(req.Name)
	if trimmedName != "" {
		product.Name = trimmedName
	}
	trimmedBaseUnit := strings.TrimSpace(req.BaseUnit)
	if trimmedBaseUnit != "" {
		product.BaseUnit = trimmedBaseUnit
	}
	if req.ProductCode != nil {
		product.ProductCode = req.ProductCode
	}
	if req.StockQty >= 0 {
		product.StockQty = req.StockQty
	}
	if req.MinStockAlert > 0 {
		product.MinStockAlert = req.MinStockAlert
	}
	if req.ImagePath != "" {
		product.ImagePath = req.ImagePath
	}

	// 3. Build existing unit lookup and validate ALL requested units before saving anything
	existingByID := make(map[int]models.ProductUnit, len(product.ProductUnits))
	finalNames := make(map[int]string, len(product.ProductUnits))
	for _, u := range product.ProductUnits {
		existingByID[u.ID] = u
		finalNames[u.ID] = u.UnitName
	}

	var unitsToUpdate []models.ProductUnit
	var unitsToCreate []models.ProductUnit
	seenUpdateIDs := make(map[int]bool)

	for _, unitReq := range req.Units {
		if unitReq.ID < 0 {
			return nil, errors.New("id satuan tidak valid")
		}
		if unitReq.ConversionFactor <= 0 {
			return nil, errors.New("conversion_factor harus lebih dari 0")
		}
		if unitReq.BuyPrice.LessThan(decimal.Zero) {
			return nil, errors.New("buy_price tidak boleh negatif")
		}
		if unitReq.SellPrice.LessThan(decimal.Zero) {
			return nil, errors.New("sell_price tidak boleh negatif")
		}

		if unitReq.ID > 0 {
			if seenUpdateIDs[unitReq.ID] {
				return nil, errors.New("id satuan duplikat dalam request")
			}
			seenUpdateIDs[unitReq.ID] = true

			existing, ok := existingByID[unitReq.ID]
			if !ok {
				return nil, errors.New("satuan tidak ditemukan atau bukan milik produk ini")
			}

			// Lock conversion_factor on saved units to keep return stock calculations accurate
			if unitReq.ConversionFactor != existing.ConversionFactor {
				return nil, errors.New("isi satuan (conversion_factor) untuk satuan yang sudah tersimpan tidak boleh diubah")
			}

			var unitName string
			if existing.ConversionFactor == 1 {
				unitName = product.BaseUnit
			} else {
				unitName = strings.TrimSpace(unitReq.UnitName)
				if unitName == "" {
					return nil, errors.New("nama satuan wajib diisi")
				}
			}

			finalNames[existing.ID] = unitName
			unitsToUpdate = append(unitsToUpdate, models.ProductUnit{
				ID:               existing.ID,
				ProductID:        product.ID,
				UnitName:         unitName,
				ConversionFactor: existing.ConversionFactor,
				BuyPrice:         unitReq.BuyPrice,
				SellPrice:        unitReq.SellPrice,
			})
		} else {
			var unitName string
			if unitReq.ConversionFactor == 1 {
				unitName = product.BaseUnit
			} else {
				unitName = strings.TrimSpace(unitReq.UnitName)
				if unitName == "" {
					return nil, errors.New("nama satuan wajib diisi")
				}
			}

			unitsToCreate = append(unitsToCreate, models.ProductUnit{
				ProductID:        product.ID,
				UnitName:         unitName,
				ConversionFactor: unitReq.ConversionFactor,
				BuyPrice:         unitReq.BuyPrice,
				SellPrice:        unitReq.SellPrice,
			})
		}
	}

	// Keep existing base unit name synced when base_unit is updated without including that unit in req.Units
	if trimmedBaseUnit != "" {
		for _, u := range product.ProductUnits {
			if u.ConversionFactor == 1 && !seenUpdateIDs[u.ID] {
				finalNames[u.ID] = product.BaseUnit
				unitsToUpdate = append(unitsToUpdate, models.ProductUnit{
					ID:               u.ID,
					ProductID:        product.ID,
					UnitName:         product.BaseUnit,
					ConversionFactor: u.ConversionFactor,
					BuyPrice:         u.BuyPrice,
					SellPrice:        u.SellPrice,
				})
			}
		}
	}

	// Reject duplicate unit names across all existing (after updates) and newly created units
	seenNames := make(map[string]bool)
	for _, name := range finalNames {
		key := strings.ToLower(strings.TrimSpace(name))
		if seenNames[key] {
			return nil, errors.New("nama satuan tidak boleh duplikat dalam satu produk")
		}
		seenNames[key] = true
	}
	for _, u := range unitsToCreate {
		key := strings.ToLower(strings.TrimSpace(u.UnitName))
		if seenNames[key] {
			return nil, errors.New("nama satuan tidak boleh duplikat dalam satu produk")
		}
		seenNames[key] = true
	}

	// 4. Save product and units atomically
	if err := s.productRepo.UpdateProductWithUnits(product, unitsToUpdate, unitsToCreate); err != nil {
		return nil, errors.New("gagal mengupdate produk: " + err.Error())
	}

	// 5. Reload product with updated units
	product, err = s.productRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("gagal memuat ulang data produk: " + err.Error())
	}

	return product, nil
}

// DeleteProduct deletes a product
func (s *InventoryService) DeleteProduct(id int) error {
	// Check if product exists
	_, err := s.productRepo.FindByID(id)
	if err != nil {
		return errors.New("produk tidak ditemukan")
	}

	if err := s.productRepo.Delete(id); err != nil {
		return errors.New("gagal menghapus produk")
	}

	return nil
}

// GetLowStockProducts retrieves products with low stock
func (s *InventoryService) GetLowStockProducts() ([]models.Product, error) {
	return s.productRepo.FindLowStock()
}

// ================== PRODUCT UNIT OPERATIONS ==================

// AddProductUnit adds a new unit variant to a product
func (s *InventoryService) AddProductUnit(productID int, req *dto.ProductUnitRequest) (*models.ProductUnit, error) {
	// Validate
	if req.ConversionFactor <= 0 {
		return nil, errors.New("conversion_factor harus lebih dari 0")
	}

	// Check product exists
	_, err := s.productRepo.FindByID(productID)
	if err != nil {
		return nil, errors.New("produk tidak ditemukan")
	}

	unit := &models.ProductUnit{
		ProductID:        productID,
		UnitName:         req.UnitName,
		ConversionFactor: req.ConversionFactor,
		BuyPrice:         req.BuyPrice,
		SellPrice:        req.SellPrice,
	}

	if err := s.productRepo.CreateUnit(unit); err != nil {
		return nil, errors.New("gagal menambah unit")
	}

	return unit, nil
}

// UpdateProductUnit updates a product unit
func (s *InventoryService) UpdateProductUnit(unitID int, req *dto.ProductUnitRequest) (*models.ProductUnit, error) {
	unit, err := s.productRepo.FindUnitByID(unitID)
	if err != nil {
		return nil, errors.New("unit tidak ditemukan")
	}

	if req.ConversionFactor > 0 && req.ConversionFactor != unit.ConversionFactor {
		return nil, errors.New("isi satuan (conversion_factor) untuk satuan yang sudah tersimpan tidak boleh diubah")
	}
	if req.UnitName != "" {
		unit.UnitName = req.UnitName
	}
	if !req.BuyPrice.IsZero() {
		unit.BuyPrice = req.BuyPrice
	}
	if !req.SellPrice.IsZero() {
		unit.SellPrice = req.SellPrice
	}

	if err := s.productRepo.UpdateUnit(unit); err != nil {
		return nil, errors.New("gagal mengupdate unit")
	}

	return unit, nil
}

// DeleteProductUnit deletes a product unit
func (s *InventoryService) DeleteProductUnit(unitID int) error {
	_, err := s.productRepo.FindUnitByID(unitID)
	if err != nil {
		return errors.New("unit tidak ditemukan")
	}

	return s.productRepo.DeleteUnit(unitID)
}
