package main

import (
  "encoding/csv"
  "os"
  "log"
  "fmt"
  "github.com/gofiber/fiber/v2"
  "github.com/gofiber/template/html/v2"
)

func main() {
  // Initialize standard Go html template engine
  engine := html.New("./views", ".html")
  // If you want to use another engine,
  // just replace with following:
  // Create a new engine with django
  // engine := django.New("./views", ".django")

  app := fiber.New(fiber.Config{
    Views: engine,
  })

  app.Get("/", func(c *fiber.Ctx) error {
    // Render index template
    return c.Render("index", fiber.Map{
      "Title": "Go Fiber Template Example",
      "Description": "An example template",
      "Greeting": "Hello, world!",
    });
  })

  app.Get("/countries", func(c *fiber.Ctx) error {
    // Render index template
    return c.Render("countries", fiber.Map{});
  })

  app.Get("/state", func(c *fiber.Ctx) error {
    csv_file, err := os.Open("data.csv")
    if err != nil {
      log.Fatal(err)
    }
    defer csv_file.Close()

    csv_reader := csv.NewReader(csv_file)
    if _, err := csv_reader.Read(); err != nil {
      panic(err)
    }

    records, err := csv_reader.ReadAll()
    if err != nil {
      return c.SendString("")
    }

    return c.Render("status", fiber.Map{"Countries":records});
  })

  app.Get("/Users", func(c *fiber.Ctx) error {
    return c.Render("users", nil)
  })

  app.Get("/user-info/:id", func(c *fiber.Ctx) error {
    id, err := c.ParamsInt("id", 0)
    if err != nil { return err }

    if id == 0 { return c.SendString("no user") }
    if id == 1 { return c.SendString("user #1 Tester is among our finest QA") }
    if id == 2 { return c.SendString("user #2 this second is is good") }
    if id == 3 { return c.SendString("user #3 we don't talk about him...") }

    return c.SendString("no user")
  });

  app.Post("/update", func(c *fiber.Ctx) error {

    countries := c.Request().PostArgs().PeekMulti("country[]")

    csv_file, err := os.Create("data.csv")
    if err != nil {
      log.Fatal(err)
    }
    defer csv_file.Close()

    csv_writer := csv.NewWriter(csv_file)
    defer csv_writer.Flush()

    records := [][]string{{"id", "country"}}
    for i, country := range countries {
      fmt.Println(string(country))
      records = append(records, []string{string(i), string(country)})
    }

    if err := csv_writer.WriteAll(records); err != nil {
      panic(err)
    }

    return c.SendString("OK")

    /*
    countries := c.Context().FormValue("country[]")
    fmt.Println(countries)

    return c.JSON(fiber.Map{
      "countries": countries,
    })
    */
  });

  app.Static("/", "./public")

  log.Fatal(app.Listen(":3000"))
}
