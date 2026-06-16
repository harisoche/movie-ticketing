package postgres

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/harisoche/ticketing-api/internal/domain"
	"github.com/harisoche/ticketing-api/internal/domain/entity"
	"github.com/harisoche/ticketing-api/internal/domain/repository"
)

type eventRepository struct {
	db *gorm.DB
}

func NewEventRepository(db *gorm.DB) repository.EventRepository {
	return &eventRepository{db: db}
}

func (r *eventRepository) ListCategories(ctx context.Context) ([]entity.Category, error) {
	var rows []categoryModel
	if err := r.db.WithContext(ctx).Order("name ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]entity.Category, len(rows))
	for i, m := range rows {
		out[i] = entity.Category{
			ID:        m.ID,
			Name:      m.Name,
			Slug:      m.Slug,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		}
	}
	return out, nil
}

type eventListRow struct {
	ID           int64     `gorm:"column:id"`
	CategoryID   int64     `gorm:"column:category_id"`
	VenueID      int64     `gorm:"column:venue_id"`
	Title        string    `gorm:"column:title"`
	Slug         string    `gorm:"column:slug"`
	Description  string    `gorm:"column:description"`
	PosterURL    *string   `gorm:"column:poster_url"`
	EventAt      time.Time `gorm:"column:event_at"`
	SalesStartAt time.Time `gorm:"column:sales_start_at"`
	SalesEndAt   time.Time `gorm:"column:sales_end_at"`
	Status       string    `gorm:"column:status"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
	CatName      string    `gorm:"column:cat_name"`
	VenName      string    `gorm:"column:ven_name"`
	VenAddr      string    `gorm:"column:ven_addr"`
	VenCity      string    `gorm:"column:ven_city"`
	MinPrice     *float64  `gorm:"column:min_price"`
}

func (r *eventRepository) ListPublishedEvents(ctx context.Context, f repository.EventFilter) ([]entity.Event, repository.PaginationMeta, error) {
	page := f.Page
	if page < 1 {
		page = 1
	}
	perPage := f.PerPage
	if perPage < 1 {
		perPage = 10
	}
	if perPage > 50 {
		perPage = 50
	}

	base := r.db.WithContext(ctx).Table("events AS e").
		Joins("JOIN categories c ON c.id = e.category_id").
		Joins("JOIN venues v ON v.id = e.venue_id").
		Where("e.status = ?", string(entity.EventStatusPublished))

	if s := strings.TrimSpace(f.Search); s != "" {
		base = base.Where("LOWER(e.title) LIKE ?", "%"+strings.ToLower(s)+"%")
	}
	if f.CategoryID != nil {
		base = base.Where("e.category_id = ?", *f.CategoryID)
	}
	if c := strings.TrimSpace(f.City); c != "" {
		base = base.Where("LOWER(v.city) = ?", strings.ToLower(c))
	}

	var total int64
	if err := base.Session(&gorm.Session{}).Distinct("e.id").Count(&total).Error; err != nil {
		return nil, repository.PaginationMeta{}, err
	}

	query := base.Session(&gorm.Session{}).
		Select(`e.*, c.name AS cat_name, v.name AS ven_name, v.address AS ven_addr, v.city AS ven_city,
			(SELECT MIN(price) FROM ticket_types tt WHERE tt.event_id = e.id) AS min_price`).
		Group("e.id, c.name, v.name, v.address, v.city")

	switch f.Sort {
	case repository.EventSortEventAtDesc:
		query = query.Order("e.event_at DESC, e.id DESC")
	case repository.EventSortPriceAsc:
		query = query.Order("min_price ASC NULLS LAST, e.id ASC")
	case repository.EventSortPriceDesc:
		query = query.Order("min_price DESC NULLS LAST, e.id DESC")
	default:
		query = query.Order("e.event_at ASC, e.id ASC")
	}

	offset := (page - 1) * perPage
	var rows []eventListRow
	if err := query.Offset(offset).Limit(perPage).Find(&rows).Error; err != nil {
		return nil, repository.PaginationMeta{}, err
	}

	events := make([]entity.Event, len(rows))
	for i, row := range rows {
		events[i] = entity.Event{
			ID:           row.ID,
			CategoryID:   row.CategoryID,
			VenueID:      row.VenueID,
			Title:        row.Title,
			Slug:         row.Slug,
			Description:  row.Description,
			PosterURL:    row.PosterURL,
			EventAt:      row.EventAt,
			SalesStartAt: row.SalesStartAt,
			SalesEndAt:   row.SalesEndAt,
			Status:       entity.EventStatus(row.Status),
			CreatedAt:    row.CreatedAt,
			UpdatedAt:    row.UpdatedAt,
			Category:     &entity.Category{ID: row.CategoryID, Name: row.CatName},
			Venue:        &entity.Venue{ID: row.VenueID, Name: row.VenName, Address: row.VenAddr, City: row.VenCity},
			MinPrice:     row.MinPrice,
		}
	}

	totalPages := int((total + int64(perPage) - 1) / int64(perPage))
	meta := repository.PaginationMeta{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
	}
	return events, meta, nil
}

func (r *eventRepository) FindPublishedEventByID(ctx context.Context, id int64) (*entity.Event, error) {
	var em eventModel
	err := r.db.WithContext(ctx).
		Where("id = ? AND status = ?", id, string(entity.EventStatusPublished)).
		First(&em).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	var cm categoryModel
	if err := r.db.WithContext(ctx).First(&cm, em.CategoryID).Error; err != nil {
		return nil, err
	}
	var vm venueModel
	if err := r.db.WithContext(ctx).First(&vm, em.VenueID).Error; err != nil {
		return nil, err
	}

	var ttRows []ticketTypeModel
	if err := r.db.WithContext(ctx).
		Where("event_id = ?", em.ID).
		Order("price ASC, id ASC").
		Find(&ttRows).Error; err != nil {
		return nil, err
	}

	ticketTypes := make([]entity.TicketType, len(ttRows))
	for i, t := range ttRows {
		ticketTypes[i] = entity.TicketType{
			ID:           t.ID,
			EventID:      t.EventID,
			Name:         t.Name,
			Price:        t.Price,
			Quota:        t.Quota,
			SoldQuantity: t.SoldQuantity,
			CreatedAt:    t.CreatedAt,
			UpdatedAt:    t.UpdatedAt,
		}
	}

	return &entity.Event{
		ID:           em.ID,
		CategoryID:   em.CategoryID,
		VenueID:      em.VenueID,
		Title:        em.Title,
		Slug:         em.Slug,
		Description:  em.Description,
		PosterURL:    em.PosterURL,
		EventAt:      em.EventAt,
		SalesStartAt: em.SalesStartAt,
		SalesEndAt:   em.SalesEndAt,
		Status:       entity.EventStatus(em.Status),
		CreatedAt:    em.CreatedAt,
		UpdatedAt:    em.UpdatedAt,
		Category:     &entity.Category{ID: cm.ID, Name: cm.Name, Slug: cm.Slug},
		Venue:        &entity.Venue{ID: vm.ID, Name: vm.Name, Address: vm.Address, City: vm.City},
		TicketTypes:  ticketTypes,
	}, nil
}
