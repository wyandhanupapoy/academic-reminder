package handlers

import (
	"academic-reminder/models"
	"academic-reminder/service"
	"github.com/gofiber/fiber/v2"
	"github.com/go-playground/validator/v10"
)

type SubjectHandler struct {
	subjectService service.SubjectService
	validator      *validator.Validate
}

func NewSubjectHandler(subjectService service.SubjectService, validator *validator.Validate) *SubjectHandler {
	return &SubjectHandler{
		subjectService: subjectService,
		validator:      validator,
	}
}

func (h *SubjectHandler) CreateSubject(c *fiber.Ctx) error {
	subject := new(models.Subject)

	if err := c.BodyParser(subject); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input format"})
	}

	if err := h.validator.Struct(subject); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	if err := h.subjectService.CreateSubject(subject); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create subject"})
	}

	return c.Status(fiber.StatusCreated).JSON(subject)
}

func (h *SubjectHandler) GetAllSubjects(c *fiber.Ctx) error {
	subjects, err := h.subjectService.GetAllSubjects()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch subjects"})
	}
	return c.Status(fiber.StatusOK).JSON(subjects)
}

func (h *SubjectHandler) UpdateSubject(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID"})
	}

	subject, err := h.subjectService.GetSubjectByID(uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Subject not found"})
	}

	if err := c.BodyParser(subject); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
	}

	if err := h.validator.Struct(subject); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	if err := h.subjectService.UpdateSubject(subject); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update subject"})
	}

	return c.JSON(subject)
}

func (h *SubjectHandler) DeleteSubject(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID"})
	}

	if err := h.subjectService.DeleteSubject(uint(id)); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete subject"})
	}

	return c.SendStatus(fiber.StatusNoContent)
}
