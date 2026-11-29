package handlers

import (
	"strconv"
	"time"

	"fimuver/internal/db"
	"fimuver/internal/models"
	"fimuver/internal/services"

	"github.com/gin-gonic/gin"
)

type CollectionHandler struct {
	db *db.Database
}

type CollectionRequest struct {
	Name        string `json:"name" required:"true"`
	Description string `json:"description" required:"true"`
	Type        string `json:"type" required:"true"`
}

type CollectionResponse struct {
	ID          uint           `json:"id"`
	UserID      uint           `json:"user_id"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	Items       []ItemResponse `json:"items,omitempty"`
}

func NewCollectionHandler(db *db.Database) *CollectionHandler {
	return &CollectionHandler{db: db}
}

func (h *CollectionHandler) GetAllCollectionsForUser(c *gin.Context) {
	userID := c.GetUint("user_id")

	svc := services.NewCollectionService(h.db)
	collections, err := svc.GetCollectionsByUserID(userID)
	if err != nil {
		serverError(c, msgFetchCollections)
		return
	}

	ok(c, newCollectionArrayResponse(collections))
}

func (h *CollectionHandler) CreateCollection(c *gin.Context) {
	var collectionDTO CollectionRequest
	if err := c.ShouldBindJSON(&collectionDTO); err != nil {
		badRequest(c, msgInvalidRequestBody)
		return
	}

	userID := c.GetUint("user_id")
	svc := services.NewCollectionService(h.db)
	col := models.Collection{
		UserID:      userID,
		Name:        collectionDTO.Name,
		Description: collectionDTO.Description,
	}
	createdCollection, err := svc.AddCollection(col)
	if err != nil {
		serverError(c, msgCreateCollection)
		return
	}

	created(c, msgCreateCollectionSuccess, newCollectionResponse(*createdCollection))
}

func (h *CollectionHandler) UpdateCollection(c *gin.Context) {
	var collectionDTO CollectionRequest
	if err := c.ShouldBindJSON(&collectionDTO); err != nil {
		badRequest(c, msgInvalidRequestBody)
		return
	}

	userID := c.GetUint("user_id")
	svc := services.NewCollectionService(h.db)
	idStr := c.Param("id")
	if idStr == "" {
		badRequest(c, msgCollectionIDRequired)
		return
	}
	id64, err := strconv.ParseUint(idStr, 10, strconv.IntSize)
	if err != nil {
		badRequest(c, msgInvalidCollectionID)
		return
	}

	existing, err := svc.GetCollectionByID(uint(id64))
	if err != nil {
		notFound(c, msgCollectionNotFound)
		return
	}
	if existing.UserID != userID {
		forbidden(c)
		return
	}

	updates := models.Collection{
		Name:        collectionDTO.Name,
		Description: collectionDTO.Description,
	}
	updated, err := svc.UpdateCollection(uint(id64), updates)
	if err != nil {
		serverError(c, msgUpdateCollection)
		return
	}

	ok(c, newCollectionResponse(*updated))
}

func (h *CollectionHandler) GetCollectionByID(c *gin.Context) {
	id64, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil {
		badRequest(c, msgInvalidCollectionID)
		return
	}

	svc := services.NewCollectionService(h.db)
	col, err := svc.GetCollectionByID(uint(id64))
	if err != nil {
		notFound(c, msgCollectionNotFound)
		return
	}
	if col.UserID != c.GetUint("user_id") {
		forbidden(c)
		return
	}

	ok(c, newCollectionResponse(*col))
}

func (h *CollectionHandler) DeleteCollection(c *gin.Context) {
	userID := c.GetUint("user_id")
	id64, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil {
		badRequest(c, msgCollectionIDRequired)
		return
	}

	svc := services.NewCollectionService(h.db)
	col, err := svc.DeleteCollection(uint(id64), userID)
	if err != nil {
		notFound(c, msgCollectionNotFound)
		return
	}
	okMessage(c, msgCollectionDeleted, newCollectionResponse(*col))
}

func newCollectionArrayResponse(c []models.Collection) []CollectionResponse {
	collections := make([]CollectionResponse, 0, len(c))
	for _, col := range c {
		collections = append(collections, newCollectionResponse(col))
	}
	return collections
}

func newCollectionResponse(c models.Collection) CollectionResponse {
	return CollectionResponse{
		ID:          c.ID,
		UserID:      c.UserID,
		Name:        c.Name,
		Description: c.Description,
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
		Items:       newItemArrayResponse(c.Items),
	}
}

func newItemArrayResponse(items []models.Item) []ItemResponse {
	responses := make([]ItemResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, newItemResponse(item))
	}
	return responses
}
