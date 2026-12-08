package handlers_test

//import (
//	"blogapi/internal/handlers"
//	"blogapi/internal/models"
//	"net/http"
//	"net/http/httptest"
//	"strings"
//	"testing"
//)
//
//type MockUserRepo struct {
//	UserReturn models.User
//	ListReturn []models.User
//	ErrReturn  error
//}
//
//func (m *MockUserRepo) Create(name, email string) (models.User, error) {
//	return m.UserReturn, m.ErrReturn
//}
//func (m *MockUserRepo) GetByID(id int) (models.User, error) {
//	return m.UserReturn, m.ErrReturn
//}
//func (m *MockUserRepo) List(limit, offset int) ([]models.User, error) {
//	return m.ListReturn, m.ErrReturn
//}
//func (m *MockUserRepo) Delete(id int) error {
//	return m.ErrReturn
//}
//
//func TestCreateHandler_OK(t *testing.T) {
//	mockRepo := &MockUserRepo{
//		UserReturn: models.User{ID: 1, Name: "Alice", Email: "alice@mail.com"},
//		ErrReturn:  nil,
//	}
//	handler := handlers.NewUserhandler(mockRepo)
//
//	body := `{"name":"Alice","email":"alice@mail.com"}`
//
//	req := httptest.NewRequest(http.MethodPost, "/api/users", strings.NewReader(body))
//
//	rr := httptest.NewRecorder()
//
//	handler.CreateHandler(rr, req)
//
//	if rr.Code != http.StatusCreated {
//		t.Errorf("Ожидали статус 201, получили %d", rr.Code)
//	}
//
//	expectedBody := `{"id":1,"name":"Alice","email":"alice@mail.com","created_at":"0001-01-01T00:00:00Z"}` + "\n"
//	if rr.Body.String() != expectedBody {
//		t.Errorf("Ожидали тело:\n%s\nПолучили:\n%s", expectedBody, rr.Body.String())
//	}
//}
//func TestGetByIDHandler_OK(t *testing.T) {
//	mockRepo := &MockUserRepo{
//		UserReturn: models.User{ID: 1, Name: "Alice", Email: "alice@mail.com"},
//		ErrReturn:  nil,
//	}
//	handler := handlers.NewUserhandler(mockRepo)
//
//	req := httptest.NewRequest(http.MethodGet, "/api/users/1", nil)
//	req.SetPathValue("id", "1")
//
//	rr := httptest.NewRecorder()
//
//	handler.GetByIDHandler(rr, req)
//
//	if rr.Code != http.StatusOK {
//		t.Errorf("Ожидали статус 200, получили %d", rr.Code)
//	}
//
//	expectedBody := `{"id":1,"name":"Alice","email":"alice@mail.com","created_at":"0001-01-01T00:00:00Z"}` + "\n"
//	if rr.Body.String() != expectedBody {
//		t.Errorf("Ожидали тело:\n%s\nПолучили:\n%s", expectedBody, rr.Body.String())
//	}
//}
//
//func TestListHandler_OK(t *testing.T) {
//	mockRepo := &MockUserRepo{
//		ListReturn: []models.User{
//			{ID: 1, Name: "Alice", Email: "alice@mail.com"},
//			{ID: 2, Name: "Aliceq", Email: "alice@mail.comq"},
//		},
//		ErrReturn: nil,
//	}
//	handler := handlers.NewUserhandler(mockRepo)
//
//	req := httptest.NewRequest(http.MethodGet, "/api/users?limit=10&offset=0", nil)
//
//	rr := httptest.NewRecorder()
//
//	handler.ListHandler(rr, req)
//
//	if rr.Code != http.StatusOK {
//		t.Errorf("Ожидали статус 200, получили %d", rr.Code)
//	}
//
//	expectedBody := `[{"id":1,"name":"Alice","email":"alice@mail.com","created_at":"0001-01-01T00:00:00Z"},{"id":2,"name":"Aliceq","email":"alice@mail.comq","created_at":"0001-01-01T00:00:00Z"}]` + "\n"
//	if rr.Body.String() != expectedBody {
//		t.Errorf("Ожидали тело:\n%s\nПолучили:\n%s", expectedBody, rr.Body.String())
//	}
//}
//
//func TestDeleteHandler_OK(t *testing.T) {
//	mockRepo := &MockUserRepo{
//		ErrReturn: nil,
//	}
//	handler := handlers.NewUserhandler(mockRepo)
//
//	req := httptest.NewRequest(http.MethodDelete, "/api/users/1", nil)
//	req.SetPathValue("id", "1")
//
//	rr := httptest.NewRecorder()
//
//	handler.DeleteHandler(rr, req)
//
//	if rr.Code != http.StatusNoContent {
//		t.Errorf("Ожидали статус 204, получили %d", rr.Code)
//	}
//
//	if rr.Body.String() != "" {
//		t.Errorf("Ожидали пустое тело, получили '%s'", rr.Body.String())
//	}
//}
