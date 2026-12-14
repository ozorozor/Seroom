package contoh_controllers

import "github.com/gofiber/fiber/v2"

// Controller = penerima request. Tugasnya: ambil input, panggil model,
// lalu render view (HTML) atau kirim JSON. Jangan taruh query/logika berat di sini.

func IndexContoh(c *fiber.Ctx) error {
	// TODO (magang): ambil data lewat model, mis.
	// data, status := contoh_models.GetListContoh(c)

	return c.Render("modules/contoh/views/index", fiber.Map{
		"Title": "Contoh Modul",
	}, c.Locals("Main").(string))
}
