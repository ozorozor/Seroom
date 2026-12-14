package master_models

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"starter-frontend/middleware"

	"github.com/gofiber/fiber/v2"
)

func List[T any](c *fiber.Ctx, path string) ([]T, error) {
	response, err := middleware.CallServiceAPI(c, http.MethodGet, path, nil, nil)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != fiber.StatusOK || !response.Success {
		return nil, fmt.Errorf("%s", response.Message)
	}
	var data []T
	if err := json.Unmarshal(response.Data, &data); err != nil {
		return nil, fmt.Errorf("format data dari service tidak valid: %w", err)
	}
	return data, nil
}

func Submit(c *fiber.Ctx, method, path string, body interface{}) error {
	response, err := middleware.CallServiceAPI(c, method, path, nil, body)
	if err != nil {
		return err
	}
	if response.StatusCode < fiber.StatusOK || response.StatusCode >= fiber.StatusMultipleChoices || !response.Success {
		return fmt.Errorf("%s", response.Message)
	}
	return nil
}

func RedirectWithMessage(c *fiber.Ctx, path string, err error) error {
	query := url.Values{}
	if err != nil {
		query.Set("error", err.Error())
	} else {
		query.Set("success", "Data berhasil disimpan")
	}
	return c.Redirect(path + "?" + query.Encode())
}
