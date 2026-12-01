package httpx

import "github.com/labstack/echo/v5"

func Bind(c *echo.Context, dst any) error {
	if err := c.Bind(&dst); err != nil {
		return err
	}
	return nil
}
