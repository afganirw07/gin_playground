package hadler 

import(
	"gin-playgroud/internal/company/entity"
	"gin-playgroud/internal/company/services"
	"net/http"
	"github.com/gin-gonic/gin"
)

type CompanyHandler struct {
	service services.CompanyService
}

func NewCompanyHandler(service services.CompanyService) *CompanyHandler {
	return &CompanyHandler{
		service: service,
	}
}

func (h *CompanyHandler) GetAllCompanies(c *gin.Context) {
	companies, err := h.service.FindAll()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": companies,
	})
}

func (h *CompanyHandler) GetCompanyById(c *gin.Context) {
	id := c.Param("id")
	company, err := h.service.FindById(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": company,
	})
}

func (h *CompanyHandler) CreateCompany(c *gin.Context) {
	var company entity.Company
	if err := c.ShouldBindJSON(&company); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	createdCompany, err := h.service.Create(company)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": createdCompany,
	})
}

func (h *CompanyHandler) UpdateCompany(c *gin.Context) {
	var company entity.Company
	if err := c.ShouldBindJSON(&company); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updatedCompany, err := h.service.Update(company)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": updatedCompany,
	})
}

func (h *CompanyHandler) DeleteCompany(c *gin.Context) {
	id := c.Param("id")
	h.service.Deleted(id)
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": "Company deleted successfully",
	})
}
