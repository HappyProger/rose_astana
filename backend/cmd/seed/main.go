// Command seed provisions the first administrator and, optionally, a demo
// catalog.
//
// It is idempotent: running it twice does not create duplicates, so it is
// safe to wire into a deployment step or run by hand after a database reset.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/google/uuid"

	authcore "github.com/Madoha/gulder.kz/backend/internal/common/auth"
	"github.com/Madoha/gulder.kz/backend/internal/common/config"
	"github.com/Madoha/gulder.kz/backend/internal/common/database"
	"github.com/Madoha/gulder.kz/backend/internal/common/database/db"
	"github.com/Madoha/gulder.kz/backend/internal/common/logger"
)

func main() {
	withDemo := flag.Bool("demo", false, "also insert a demo catalog of categories and products")
	flag.Parse()

	if err := run(*withDemo); err != nil {
		fmt.Fprintf(os.Stderr, "seed failed: %v\n", err)
		os.Exit(1)
	}
}

func run(withDemo bool) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	log := logger.New(logger.Options{Format: logger.FormatText})

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	pool, err := database.NewPool(ctx, cfg.Database, log)
	if err != nil {
		return err
	}
	defer pool.Close()

	store := database.NewStore(pool)

	if err := seedAdmin(ctx, store); err != nil {
		return err
	}

	if withDemo {
		if err := seedDemo(ctx, store); err != nil {
			return err
		}
		if err := seedConstructor(ctx, store); err != nil {
			return err
		}
	}

	fmt.Println("seed complete")
	return nil
}

// seedAdmin creates the first administrator account.
//
// The password comes from the environment and is never defaulted: shipping a
// known default admin password is how a production deployment ends up with an
// open door nobody remembers to close.
func seedAdmin(ctx context.Context, store *database.Store) error {
	existing, err := store.CountAdmins(ctx)
	if err != nil {
		return fmt.Errorf("count admins: %w", err)
	}
	if existing > 0 {
		fmt.Printf("admin already exists (%d), skipping\n", existing)
		return nil
	}

	email := os.Getenv("ADMIN_EMAIL")
	password := os.Getenv("ADMIN_PASSWORD")

	if email == "" || password == "" {
		return errors.New("ADMIN_EMAIL and ADMIN_PASSWORD must be set to create the first administrator")
	}
	if len(password) < 12 {
		return errors.New("ADMIN_PASSWORD must be at least 12 characters")
	}

	hash, err := authcore.HashPassword(password)
	if err != nil {
		return err
	}

	user, err := store.CreateUser(ctx, db.CreateUserParams{
		Email:        email,
		PasswordHash: hash,
		Role:         string(authcore.RoleAdmin),
		FullName:     "Администратор",
		Phone:        "",
	})
	if err != nil {
		return fmt.Errorf("create admin: %w", err)
	}

	fmt.Printf("created administrator %s\n", user.Email)
	return nil
}

type demoProduct struct {
	slug     string
	nameRu   string
	nameKk   string
	descRu   string
	descKk   string
	price    int64
	oldPrice *int64
	stock    int32
	featured bool
}

func seedDemo(ctx context.Context, store *database.Store) error {
	categories := []struct {
		slug   string
		nameRu string
		nameKk string
		descRu string
		descKk string
		order  int32
	}{
		{"bukety", "Букеты", "Гүл шоқтары", "Авторские букеты из свежих цветов", "Жаңа гүлдерден жасалған авторлық шоқтар", 1},
		{"rozy", "Розы", "Раушандар", "Классические и премиальные сорта роз", "Классикалық және премиум раушан сорттары", 2},
		{"korziny", "Корзины", "Себеттер", "Цветочные композиции в корзинах", "Себеттердегі гүл композициялары", 3},
		{"podarki", "Подарки", "Сыйлықтар", "Дополнения к букету", "Гүл шоғына қосымша", 4},
	}

	categoryIDs := make(map[string]uuid.UUID, len(categories))

	for _, c := range categories {
		// Look the slug up first so a re-run reuses the existing row instead
		// of failing on the unique index.
		existing, err := store.GetCategoryBySlug(ctx, c.slug)
		if err == nil {
			categoryIDs[c.slug] = existing.ID
			continue
		}
		if !database.IsNoRows(err) {
			return fmt.Errorf("get category %s: %w", c.slug, err)
		}

		created, err := store.CreateCategory(ctx, db.CreateCategoryParams{
			Slug:          c.slug,
			NameRu:        c.nameRu,
			NameKk:        c.nameKk,
			DescriptionRu: c.descRu,
			DescriptionKk: c.descKk,
			SortOrder:     c.order,
			IsActive:      true,
		})
		if err != nil {
			return fmt.Errorf("create category %s: %w", c.slug, err)
		}
		categoryIDs[c.slug] = created.ID
	}

	discounted := int64(21000)

	products := map[string][]demoProduct{
		"bukety": {
			{"buket-nezhnost", "Букет «Нежность»", "«Нәзіктік» шоғы",
				"Пионовидные розы, эустома и эвкалипт в матовой упаковке.",
				"Пион тәрізді раушан, эустома және эвкалипт.", 18500, nil, 12, true},
			{"buket-vesna", "Букет «Весна»", "«Көктем» шоғы",
				"Тюльпаны, ранункулюсы и гиацинты — дыхание весны.",
				"Қызғалдақ, ранункулюс және гиацинт.", 16000, &discounted, 8, true},
		},
		"rozy": {
			{"rozy-51-krasnaya", "51 красная роза", "51 қызыл раушан",
				"Классический жест: 51 роза сорта Freedom, 60 см.",
				"Классикалық сый: 51 Freedom раушаны, 60 см.", 42000, nil, 5, true},
			{"rozy-25-pionovidnye", "25 пионовидных роз", "25 пион тәрізді раушан",
				"Пионовидные розы Дэвида Остина в шляпной коробке.",
				"Дэвид Остин раушандары қалпақ қорабында.", 38000, nil, 3, false},
		},
		"korziny": {
			{"korzina-letnyaya", "Корзина «Летняя»", "«Жазғы» себет",
				"Гортензия, розы и полевые цветы в плетёной корзине.",
				"Гортензия, раушан және дала гүлдері.", 27500, nil, 4, true},
		},
		"podarki": {
			{"otkrytka-ruchnaya", "Открытка ручной работы", "Қолдан жасалған открытка",
				"Авторская открытка с каллиграфией.", "Каллиграфиясы бар авторлық открытка.", 1500, nil, 50, false},
		},
	}

	attributes := func(heightRu, heightKk, countRu, countKk string) []byte {
		encoded, _ := json.Marshal([]map[string]string{
			{"key": "height", "label_ru": "Высота", "label_kk": "Биіктігі",
				"value_ru": heightRu, "value_kk": heightKk},
			{"key": "count", "label_ru": "Количество цветов", "label_kk": "Гүл саны",
				"value_ru": countRu, "value_kk": countKk},
		})
		return encoded
	}

	created := 0
	for categorySlug, items := range products {
		categoryID, ok := categoryIDs[categorySlug]
		if !ok {
			continue
		}

		for _, p := range items {
			exists, err := store.ProductSlugExists(ctx, db.ProductSlugExistsParams{
				Slug:      p.slug,
				ExcludeID: uuid.Nil,
			})
			if err != nil {
				return fmt.Errorf("check product slug %s: %w", p.slug, err)
			}
			if exists {
				continue
			}

			if _, err := store.CreateProduct(ctx, db.CreateProductParams{
				Slug:          p.slug,
				CategoryID:    categoryID,
				NameRu:        p.nameRu,
				NameKk:        p.nameKk,
				DescriptionRu: p.descRu,
				DescriptionKk: p.descKk,
				Price:         p.price,
				OldPrice:      p.oldPrice,
				StockQuantity: p.stock,
				IsActive:      true,
				IsFeatured:    p.featured,
				Attributes:    attributes("50 см", "50 см", "15 шт", "15 дана"),
			}); err != nil {
				return fmt.Errorf("create product %s: %w", p.slug, err)
			}
			created++
		}
	}

	fmt.Printf("demo catalog: %d categories, %d new products\n", len(categoryIDs), created)
	return nil
}

// seedConstructor fills the bouquet constructor's palette.
//
// Without at least one flower and one wrapping the constructor renders an
// empty page, so a demo installation needs both to be worth looking at.
func seedConstructor(ctx context.Context, store *database.Store) error {
	flowers := []struct {
		slug     string
		nameRu   string
		nameKk   string
		price    int64
		stock    int32
		color    string
		minStems int32
		maxStems int32
	}{
		{"roza-krasnaya", "Роза красная", "Қызыл раушан", 900, 120, "#C0392B", 1, 101},
		{"roza-belaya", "Роза белая", "Ақ раушан", 900, 80, "#F5F0E8", 1, 101},
		{"roza-pionovidnaya", "Пионовидная роза", "Пион тәрізді раушан", 1800, 40, "#E8B4B8", 1, 51},
		{"tyulpan", "Тюльпан", "Қызғалдақ", 500, 200, "#E74C3C", 5, 101},
		{"gortenziya", "Гортензия", "Гортензия", 3500, 25, "#8E9BC4", 1, 15},
		{"eustoma", "Эустома", "Эустома", 1200, 60, "#F2E8D5", 3, 51},
		{"khrizantema", "Хризантема", "Хризантема", 700, 90, "#F4D03F", 3, 51},
		{"evkalipt", "Эвкалипт", "Эвкалипт", 400, 150, "#7D9471", 1, 31},
	}

	created := 0
	for i, f := range flowers {
		exists, err := store.FlowerSlugExists(ctx, db.FlowerSlugExistsParams{
			Slug: f.slug, ExcludeID: uuid.Nil,
		})
		if err != nil {
			return fmt.Errorf("check flower %s: %w", f.slug, err)
		}
		if exists {
			continue
		}

		if _, err := store.CreateFlower(ctx, db.CreateFlowerParams{
			Slug:          f.slug,
			NameRu:        f.nameRu,
			NameKk:        f.nameKk,
			Price:         f.price,
			StockQuantity: f.stock,
			ColorHex:      f.color,
			MinPerBouquet: f.minStems,
			MaxPerBouquet: f.maxStems,
			IsActive:      true,
			SortOrder:     int32(i),
		}); err != nil {
			return fmt.Errorf("create flower %s: %w", f.slug, err)
		}
		created++
	}

	wrappings := []struct {
		slug   string
		nameRu string
		nameKk string
		descRu string
		descKk string
		price  int64
	}{
		{"kraft", "Крафтовая бумага", "Крафт қағазы",
			"Матовая бумага и лента в тон", "Күңгірт қағаз және үйлесімді лента", 1500},
		{"korean", "Корейская упаковка", "Корей орамасы",
			"Несколько слоёв матовой плёнки", "Күңгірт үлдірдің бірнеше қабаты", 2500},
		{"hatbox", "Шляпная коробка", "Қалпақ қорабы",
			"Круглая коробка с флористической губкой", "Флористикалық губкасы бар дөңгелек қорап", 4500},
		{"basket", "Плетёная корзина", "Тоқыма себет",
			"Корзина с ручкой, композиция держит форму", "Тұтқасы бар себет", 6000},
	}

	for i, w := range wrappings {
		exists, err := store.WrappingSlugExists(ctx, db.WrappingSlugExistsParams{
			Slug: w.slug, ExcludeID: uuid.Nil,
		})
		if err != nil {
			return fmt.Errorf("check wrapping %s: %w", w.slug, err)
		}
		if exists {
			continue
		}

		if _, err := store.CreateWrapping(ctx, db.CreateWrappingParams{
			Slug:          w.slug,
			NameRu:        w.nameRu,
			NameKk:        w.nameKk,
			DescriptionRu: w.descRu,
			DescriptionKk: w.descKk,
			Price:         w.price,
			IsActive:      true,
			SortOrder:     int32(i),
		}); err != nil {
			return fmt.Errorf("create wrapping %s: %w", w.slug, err)
		}
	}

	fmt.Printf("constructor: %d new flowers, %d wrappings\n", created, len(wrappings))
	return nil
}
