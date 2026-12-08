package database

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/cinetix/api/internal/config"
	"github.com/cinetix/api/internal/pkg"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type seedMovie struct {
	TMDBID       int64
	Title        string
	Overview     string
	PosterURL    string
	BackdropURL  string
	TrailerKey   string
	DurationMins int
	Rating       float64
	ReleaseDate  string
	Status       string
}

var curatedMovies = []seedMovie{
	{
		TMDBID:       693134,
		Title:        "Dune: Part Two",
		Overview:     "Paul Atreides bersatu dengan Chani dan bangsa Fremen sambil merencanakan pembalasan terhadap para konspirator yang menghancurkan keluarganya di gurun Arrakis.",
		PosterURL:    "https://image.tmdb.org/t/p/w500/1pdfLvkbY9ohJlCjQH2CZjjYVvJ.jpg",
		BackdropURL:  "https://image.tmdb.org/t/p/w1280/xOMo8BRK7PfcJv9JCnx7s5hj0PX.jpg",
		TrailerKey:   "Way9Dexny3w",
		DurationMins: 166,
		Rating:       8.3,
		ReleaseDate:  "2024-02-28",
		Status:       "now_playing",
	},
	{
		TMDBID:       157336,
		Title:        "Interstellar",
		Overview:     "Tim penjelajah antariksa melewati lubang cacing di ruang angkasa dalam upaya memastikan kelangsungan hidup umat manusia di tengah krisis pangan Bumi.",
		PosterURL:    "https://image.tmdb.org/t/p/w500/gEU2QniE6E77NI6lCU6MxlNBvIx.jpg",
		BackdropURL:  "https://image.tmdb.org/t/p/w1280/xJHokMbljvjADYdit5fK5VQsXEG.jpg",
		TrailerKey:   "zSWdZVtXT7E",
		DurationMins: 169,
		Rating:       8.6,
		ReleaseDate:  "2014-11-05",
		Status:       "now_playing",
	},
	{
		TMDBID:       1022789,
		Title:        "Inside Out 2",
		Overview:     "Pikiran Riley yang baru menginjak remaja mengalami renovasi mendadak untuk memberi ruang bagi emosi baru yang tak terduga: Anxiety, Envy, Ennui, dan Embarrassment.",
		PosterURL:    "https://image.tmdb.org/t/p/w500/vpnVM9B6NMmQpWeZvzLvDESb2QY.jpg",
		BackdropURL:  "https://image.tmdb.org/t/p/w1280/stKGOm8UyhuLPR9sZLjs5AkmncA.jpg",
		TrailerKey:   "LEjhY15eCx0",
		DurationMins: 96,
		Rating:       7.7,
		ReleaseDate:  "2024-06-12",
		Status:       "now_playing",
	},
	{
		TMDBID:       533535,
		Title:        "Deadpool & Wolverine",
		Overview:     "Wade Wilson berusaha hidup tenang sebagai warga sipil hingga ancaman eksistensial memaksanya kembali mengenakan kostum dan membujuk Wolverine yang enggan.",
		PosterURL:    "https://image.tmdb.org/t/p/w500/8cdWjvZQUExUUTzyp4t6EDMubfO.jpg",
		BackdropURL:  "https://image.tmdb.org/t/p/w1280/yDHYTfA3R0jFYba16jBB1ef8oIt.jpg",
		TrailerKey:   "73_1biulkYk",
		DurationMins: 128,
		Rating:       7.8,
		ReleaseDate:  "2024-07-24",
		Status:       "now_playing",
	},
	{
		TMDBID:       786892,
		Title:        "Furiosa: A Mad Max Saga",
		Overview:     "Saat dunia runtuh, Furiosa muda direnggut dari Green Place of Many Mothers dan jatuh ke tangan gerombolan Biker Horde yang dipimpin Warlord Dementus.",
		PosterURL:    "https://image.tmdb.org/t/p/w500/iADOJ8Zymht2JPMoy3R7xceZprc.jpg",
		BackdropURL:  "https://image.tmdb.org/t/p/w1280/wNAhuOZ3Zf84jCIlrcI6JhgmY5q.jpg",
		TrailerKey:   "XJMuhwVlca4",
		DurationMins: 148,
		Rating:       7.6,
		ReleaseDate:  "2024-05-22",
		Status:       "now_playing",
	},
	{
		TMDBID:       1184918,
		Title:        "The Wild Robot",
		Overview:     "Setelah kapal karam, robot cerdas bernama Roz terdampar di pulau tak berpenghuni dan perlahan belajar beradaptasi serta merawat seekor anak angsa yatim piatu.",
		PosterURL:    "https://image.tmdb.org/t/p/w500/wTnV3PCVW5O92JMrFvvrRcV39RU.jpg",
		BackdropURL:  "https://image.tmdb.org/t/p/w1280/417tYZ4XUyJrtyZXj7HpvWf1E8f.jpg",
		TrailerKey:   "67vbA5ZJdKQ",
		DurationMins: 102,
		Rating:       8.4,
		ReleaseDate:  "2024-09-27",
		Status:       "now_playing",
	},
	{
		TMDBID:       912649,
		Title:        "Venom: The Last Dance",
		Overview:     "Eddie dan Venom kini menjadi buronan dari dua dunia sekaligus. Ketika jaring pengepungan semakin rapat, keduanya dipaksa mengambil keputusan yang menghancurkan.",
		PosterURL:    "https://image.tmdb.org/t/p/w500/aosm8NMQ3UyoBVpSxyimorCQykC.jpg",
		BackdropURL:  "https://image.tmdb.org/t/p/w1280/3V4kLQg0kSqPLctI5ziYWabAZYF.jpg",
		TrailerKey:   "__2bjWbetsA",
		DurationMins: 109,
		Rating:       6.8,
		ReleaseDate:  "2024-10-23",
		Status:       "now_playing",
	},
	{
		TMDBID:       558449,
		Title:        "Gladiator II",
		Overview:     "Bertahun-tahun setelah menyaksikan gugurnya Maximus, Lucius dipaksa memasuki Colosseum setelah tanah airnya ditaklukkan oleh dua kaisar kejam Romawi.",
		PosterURL:    "https://image.tmdb.org/t/p/w500/2cxhvwyEwRlysAmRH4iodkvo0z5.jpg",
		BackdropURL:  "https://image.tmdb.org/t/p/w1280/euYIwmwkmz95mnXvufEmbL6ovhZ.jpg",
		TrailerKey:   "4rgYUipGJNo",
		DurationMins: 148,
		Rating:       7.0,
		ReleaseDate:  "2024-11-13",
		Status:       "now_playing",
	},
	{
		TMDBID:       402431,
		Title:        "Wicked",
		Overview:     "Di negeri Oz sebelum kedatangan Dorothy, Elphaba yang berkulit hijau menjalin persahabatan tak terduga dengan Glinda yang populer di Universitas Shiz.",
		PosterURL:    "https://image.tmdb.org/t/p/w500/xDGbZ0JJ3mYaGKy4Nzd9Kph6M9L.jpg",
		BackdropURL:  "https://image.tmdb.org/t/p/w1280/uKb22E0nlzr914bA9KyA5CVCOlV.jpg",
		TrailerKey:   "6COmYeLsz4c",
		DurationMins: 160,
		Rating:       7.6,
		ReleaseDate:  "2024-11-20",
		Status:       "now_playing",
	},
	{
		TMDBID:       1241982,
		Title:        "Moana 2",
		Overview:     "Setelah menerima panggilan tak terduga dari leluhur pelautnya, Moana harus berlayar ke lautan jauh Oceania menuju perairan berbahaya yang lama terlupakan.",
		PosterURL:    "https://image.tmdb.org/t/p/w500/aLVkiINlIeCkcZIzb7XHzPYgO6L.jpg",
		BackdropURL:  "https://image.tmdb.org/t/p/w1280/tElnmtQ6yz1PjN1kePNl8yMSb59.jpg",
		TrailerKey:   "hDZ7y8RP5HE",
		DurationMins: 100,
		Rating:       7.1,
		ReleaseDate:  "2024-11-27",
		Status:       "now_playing",
	},
	{
		TMDBID:       933260,
		Title:        "The Substance",
		Overview:     "Seorang bintang televisi yang meredup memutuskan mencoba serum eksperimental dari pasar gelap yang menjanjikan versi dirinya yang lebih muda dan sempurna.",
		PosterURL:    "https://image.tmdb.org/t/p/w500/lqoMzCcZYEFK729d6qzt349fB4o.jpg",
		BackdropURL:  "https://image.tmdb.org/t/p/w1280/7h6TqPB3ESmsrVbxCxO8r4r55mL.jpg",
		TrailerKey:   "LNlrGhBpYjc",
		DurationMins: 141,
		Rating:       7.3,
		ReleaseDate:  "2024-09-20",
		Status:       "now_playing",
	},
	{
		TMDBID:       426063,
		Title:        "Nosferatu",
		Overview:     "Kisah obsesi gelap antara seorang wanita muda yang dihantui di Jerman abad ke-19 dan vampir Transilvania kuno yang menguntitnya hingga membawa teror tak terbayangkan.",
		PosterURL:    "https://image.tmdb.org/t/p/w500/5qGIxdEO841C0tdY8vOdLoRVrr0.jpg",
		BackdropURL:  "https://image.tmdb.org/t/p/w1280/uWOJbarUXfVf6B4o0368dhggIP8.jpg",
		TrailerKey:   "nulvPacw7Jk",
		DurationMins: 132,
		Rating:       7.2,
		ReleaseDate:  "2024-12-25",
		Status:       "now_playing",
	},
	{
		TMDBID:       939243,
		Title:        "Sonic the Hedgehog 3",
		Overview:     "Sonic, Knuckles, dan Tails bersatu kembali menghadapi lawan baru yang tangguh, Shadow, sosok misterius dengan kekuatan yang belum pernah mereka hadapi sebelumnya.",
		PosterURL:    "https://image.tmdb.org/t/p/w500/d8Ryb8AunYAuycVKDp5HpdWPKgC.jpg",
		BackdropURL:  "https://image.tmdb.org/t/p/w1280/zOpe0eHsq0A2NvNyBbtT6sj53qV.jpg",
		TrailerKey:   "qSu6i2iFMO0",
		DurationMins: 110,
		Rating:       7.8,
		ReleaseDate:  "2024-12-20",
		Status:       "now_playing",
	},
	{
		TMDBID:       872585,
		Title:        "Oppenheimer",
		Overview:     "Kisah fisikawan teoretis J. Robert Oppenheimer dan perannya yang krusial dalam pengembangan senjata nuklir pertama dalam Proyek Manhattan.",
		PosterURL:    "https://image.tmdb.org/t/p/w500/8Gxv8gSFCU0XGDykEGv7zR1n2ua.jpg",
		BackdropURL:  "https://image.tmdb.org/t/p/w1280/fm6KqXpk3M2HVveHwCrBSSBaO0V.jpg",
		TrailerKey:   "uYPbbksJxIg",
		DurationMins: 180,
		Rating:       8.1,
		ReleaseDate:  "2023-07-19",
		Status:       "now_playing",
	},
	{
		TMDBID:       822119,
		Title:        "Captain America: Brave New World",
		Overview:     "Setelah bertemu Presiden AS yang baru terpilih, Sam Wilson mendapati dirinya berada di tengah insiden internasional dan harus mengungkap dalang konspirasi global.",
		PosterURL:    "https://image.tmdb.org/t/p/w500/pzIddUEMWhWzfvLI3TwxUG2wGoi.jpg",
		BackdropURL:  "https://image.tmdb.org/t/p/w1280/8eifdha9GQeZAkexgtD45546XKx.jpg",
		TrailerKey:   "1pHDWnXmK7Y",
		DurationMins: 118,
		Rating:       6.5,
		ReleaseDate:  "2027-02-14",
		Status:       "coming_soon",
	},
	{
		TMDBID:       986056,
		Title:        "Thunderbolts*",
		Overview:     "Sekelompok antihero yang terjebak dalam perangkap mematikan dipaksa menjalankan misi berbahaya yang akan memaksa mereka menghadapi masa lalu kelam masing-masing.",
		PosterURL:    "https://image.tmdb.org/t/p/w500/m9EtP1Yrzv6v7dMaC9mRaGhd1um.jpg",
		BackdropURL:  "https://image.tmdb.org/t/p/w1280/rthMuZfFv4fqEU4JVbgSW9wQ8rs.jpg",
		TrailerKey:   "v-94Snw-H4o",
		DurationMins: 126,
		Rating:       7.4,
		ReleaseDate:  "2027-05-02",
		Status:       "coming_soon",
	},
	{
		TMDBID:       575265,
		Title:        "Mission: Impossible - The Final Reckoning",
		Overview:     "Ethan Hunt dan tim IMF berpacu melawan waktu dalam misi paling berisiko untuk menghentikan kecerdasan buatan Entity yang mengancam tatanan dunia.",
		PosterURL:    "https://image.tmdb.org/t/p/w500/z53D72EAOxGRqdr7KXXWp9dJiDe.jpg",
		BackdropURL:  "https://image.tmdb.org/t/p/w1280/538U9EkPH2pgn6z2H45eD4wT8bL.jpg",
		TrailerKey:   "fsQgc9pCyDU",
		DurationMins: 169,
		Rating:       7.9,
		ReleaseDate:  "2027-05-23",
		Status:       "coming_soon",
	},
	{
		TMDBID:       1061474,
		Title:        "Superman",
		Overview:     "Clark Kent berjuang mendamaikan warisan Krypton-nya dengan kehidupan manusianya di Smallville sambil menjadi simbol harapan dan keadilan bagi dunia.",
		PosterURL:    "https://image.tmdb.org/t/p/w500/ombsmhYUqR4qqOLOxAyr5V8hbyv.jpg",
		BackdropURL:  "https://image.tmdb.org/t/p/w1280/eU7IfdWq8KQy0oNd4kKXS0QUR08.jpg",
		TrailerKey:   "uhUht6vAsMY",
		DurationMins: 129,
		Rating:       7.5,
		ReleaseDate:  "2027-07-11",
		Status:       "coming_soon",
	},
	{
		TMDBID:       617126,
		Title:        "The Fantastic Four: First Steps",
		Overview:     "Di dunia retro-futuristik dekade 1960-an, keluarga pertama pahlawan super menghadapi ancaman kosmik Galactus dan utusannya, Silver Surfer.",
		PosterURL:    "https://image.tmdb.org/t/p/w500/x26MtUlwtWD26d0G0FXcppxCJio.jpg",
		BackdropURL:  "https://image.tmdb.org/t/p/w1280/s94NjfKkcSczZ1FembwmQZwsuwY.jpg",
		TrailerKey:   "pAsmrKyMqaA",
		DurationMins: 130,
		Rating:       7.3,
		ReleaseDate:  "2027-07-25",
		Status:       "coming_soon",
	},
	{
		TMDBID:       83533,
		Title:        "Avatar: Fire and Ash",
		Overview:     "Jake Sully dan Neytiri menghadapi suku Na'vi baru yang agresif dari wilayah vulkanik Pandora saat konflik antara klan dan manusia kembali memanas.",
		PosterURL:    "https://image.tmdb.org/t/p/w500/bRBeSHfGHwkEpImlhxPmOcUsaeg.jpg",
		BackdropURL:  "https://image.tmdb.org/t/p/w1280/8rpDcsfLJypbO6vREc0547VKqEv.jpg",
		TrailerKey:   "d9MyW72ELq0",
		DurationMins: 192,
		Rating:       8.0,
		ReleaseDate:  "2027-12-19",
		Status:       "coming_soon",
	},
}

type seedCinema struct {
	Name    string
	City    string
	Address string
	Studios []struct {
		Name string
		Rows int
		Cols int
	}
}

var curatedCinemas = []seedCinema{
	{
		Name:    "CineTix Grand Indonesia",
		City:    "Jakarta",
		Address: "Jl. M.H. Thamrin No.1, Menteng, Jakarta Pusat",
		Studios: []struct {
			Name string
			Rows int
			Cols int
		}{
			{Name: "Studio 1 IMAX", Rows: 10, Cols: 14},
			{Name: "Studio 2", Rows: 8, Cols: 12},
			{Name: "Studio 3 Premiere", Rows: 8, Cols: 12},
		},
	},
	{
		Name:    "CineTix Senayan City",
		City:    "Jakarta",
		Address: "Jl. Asia Afrika Lot.19, Tanah Abang, Jakarta Pusat",
		Studios: []struct {
			Name string
			Rows int
			Cols int
		}{
			{Name: "Studio 1", Rows: 8, Cols: 12},
			{Name: "Studio 2 Dolby", Rows: 10, Cols: 14},
		},
	},
	{
		Name:    "CineTix Paris Van Java",
		City:    "Bandung",
		Address: "Jl. Sukajadi No.131-139, Sukajadi, Bandung",
		Studios: []struct {
			Name string
			Rows int
			Cols int
		}{
			{Name: "Studio 1", Rows: 8, Cols: 12},
			{Name: "Studio 2", Rows: 10, Cols: 14},
		},
	},
	{
		Name:    "CineTix 23 Paskal",
		City:    "Bandung",
		Address: "Jl. Pasir Kaliki No.25-27, Andir, Bandung",
		Studios: []struct {
			Name string
			Rows int
			Cols int
		}{
			{Name: "Studio 1", Rows: 8, Cols: 12},
			{Name: "Studio 2", Rows: 8, Cols: 12},
			{Name: "Studio 3 Velox", Rows: 10, Cols: 14},
		},
	},
	{
		Name:    "CineTix Tunjungan Plaza",
		City:    "Surabaya",
		Address: "Jl. Jenderal Basuki Rachmat No.8-12, Genteng, Surabaya",
		Studios: []struct {
			Name string
			Rows int
			Cols int
		}{
			{Name: "Studio 1", Rows: 10, Cols: 14},
			{Name: "Studio 2", Rows: 8, Cols: 12},
		},
	},
}

func RunSeed(ctx context.Context, pool *pgxpool.Pool, cfg *config.Config) error {
	// 1. Seed Demo Users
	custHash, err := bcrypt.GenerateFromPassword([]byte(cfg.DemoCustomerPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash demo customer password: %w", err)
	}
	adminHash, err := bcrypt.GenerateFromPassword([]byte(cfg.DemoAdminPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash demo admin password: %w", err)
	}

	var customerID, adminID int64
	err = pool.QueryRow(ctx, `
		INSERT INTO users (name, email, password_hash, role, is_demo)
		VALUES ('Raka Pratama (Demo)', 'demo.customer@cinetix.test', $1, 'customer', TRUE)
		ON CONFLICT (email) DO UPDATE SET name = EXCLUDED.name, password_hash = EXCLUDED.password_hash, is_demo = TRUE
		RETURNING id
	`, string(custHash)).Scan(&customerID)
	if err != nil {
		return fmt.Errorf("seed demo customer: %w", err)
	}

	err = pool.QueryRow(ctx, `
		INSERT INTO users (name, email, password_hash, role, is_demo)
		VALUES ('Sinta Wijaya (Admin Demo)', 'demo.admin@cinetix.test', $1, 'admin', TRUE)
		ON CONFLICT (email) DO UPDATE SET name = EXCLUDED.name, password_hash = EXCLUDED.password_hash, is_demo = TRUE
		RETURNING id
	`, string(adminHash)).Scan(&adminID)
	if err != nil {
		return fmt.Errorf("seed demo admin: %w", err)
	}
	_ = adminID

	// 2. Seed Movies (20 movies)
	var nowPlayingIDs []int64
	var movieDurations = make(map[int64]int)
	for _, m := range curatedMovies {
		var mID int64
		err := pool.QueryRow(ctx, `
			INSERT INTO movies (tmdb_id, title, overview, poster_url, backdrop_url, trailer_key, duration_mins, rating, release_date, status, synced_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9::date, $10, now())
			ON CONFLICT (tmdb_id) DO UPDATE SET
				title = EXCLUDED.title,
				overview = EXCLUDED.overview,
				poster_url = EXCLUDED.poster_url,
				backdrop_url = EXCLUDED.backdrop_url,
				trailer_key = EXCLUDED.trailer_key,
				duration_mins = EXCLUDED.duration_mins,
				rating = EXCLUDED.rating,
				status = EXCLUDED.status,
				synced_at = now()
			RETURNING id
		`, m.TMDBID, m.Title, m.Overview, m.PosterURL, m.BackdropURL, m.TrailerKey, m.DurationMins, m.Rating, m.ReleaseDate, m.Status).Scan(&mID)
		if err != nil {
			return fmt.Errorf("seed movie %s: %w", m.Title, err)
		}
		if m.Status == "now_playing" {
			nowPlayingIDs = append(nowPlayingIDs, mID)
		}
		movieDurations[mID] = m.DurationMins
	}

	// 3. Seed Cinemas, Studios, Seats (skip if already seeded)
	var cinemaCount int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM cinemas`).Scan(&cinemaCount); err != nil {
		return fmt.Errorf("count cinemas: %w", err)
	}

	var studioIDs []int64
	if cinemaCount == 0 {
		for _, c := range curatedCinemas {
			var cinemaID int64
			err := pool.QueryRow(ctx, `
				INSERT INTO cinemas (name, city, address, is_core)
				VALUES ($1, $2, $3, TRUE)
				RETURNING id
			`, c.Name, c.City, c.Address).Scan(&cinemaID)
			if err != nil {
				return fmt.Errorf("seed cinema %s: %w", c.Name, err)
			}

			for _, st := range c.Studios {
				var studioID int64
				err := pool.QueryRow(ctx, `
					INSERT INTO studios (cinema_id, name, total_rows, total_cols, is_core)
					VALUES ($1, $2, $3, $4, TRUE)
					RETURNING id
				`, cinemaID, st.Name, st.Rows, st.Cols).Scan(&studioID)
				if err != nil {
					return fmt.Errorf("seed studio %s: %w", st.Name, err)
				}
				studioIDs = append(studioIDs, studioID)

				if err := GenerateSeatsForStudio(ctx, pool, studioID, st.Rows, st.Cols); err != nil {
					return fmt.Errorf("seed seats for studio %s: %w", st.Name, err)
				}
			}
		}
	} else {
		rows, err := pool.Query(ctx, `SELECT id FROM studios ORDER BY id`)
		if err != nil {
			return fmt.Errorf("load studios: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var sid int64
			if err := rows.Scan(&sid); err != nil {
				return err
			}
			studioIDs = append(studioIDs, sid)
		}
	}

	// 4. Seed Showtimes for 7 days ahead (only if no future showtimes exist)
	var upcomingCount int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM showtimes WHERE start_time > now()`).Scan(&upcomingCount); err != nil {
		return fmt.Errorf("count showtimes: %w", err)
	}

	if upcomingCount == 0 && len(studioIDs) > 0 && len(nowPlayingIDs) > 0 {
		nowWIB := time.Now().In(pkg.WIBLocation)
		todayStartWIB := time.Date(nowWIB.Year(), nowWIB.Month(), nowWIB.Day(), 0, 0, 0, 0, pkg.WIBLocation)

		// Add an immediate check-in-ready showtime starting 45 minutes from now on Studio 1
		// so recruiters can test E-Ticket + Admin Check-in right away!
		soonStart := time.Now().UTC().Add(45 * time.Minute).Truncate(time.Minute)
		soonMovieID := nowPlayingIDs[0]
		soonDuration := movieDurations[soonMovieID]
		soonEnd := soonStart.Add(time.Duration(soonDuration+15) * time.Minute)
		_, _ = pool.Exec(ctx, `
			INSERT INTO showtimes (movie_id, studio_id, start_time, end_time, price)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT DO NOTHING
		`, soonMovieID, studioIDs[0], soonStart, soonEnd, 55000)

		slotHours := []int{11, 15, 19, 22}
		slotMinutes := []int{0, 0, 0, 15}
		basePrices := []int64{45000, 50000, 55000, 60000}

		for day := 0; day < 7; day++ {
			for sIdx, studioID := range studioIDs {
				for slIdx, hr := range slotHours {
					startWIB := todayStartWIB.AddDate(0, 0, day).Add(time.Duration(hr)*time.Hour + time.Duration(slotMinutes[slIdx])*time.Minute)
					// Skip slots in the past or colliding with the immediate demo slot on studio 0 day 0
					if startWIB.Before(time.Now().Add(15 * time.Minute)) {
						continue
					}
					if day == 0 && sIdx == 0 && startWIB.Before(soonEnd.Add(15*time.Minute)) {
						continue
					}

					movieID := nowPlayingIDs[(day*3+sIdx+slIdx)%len(nowPlayingIDs)]
					dur := movieDurations[movieID]
					endTime := startWIB.UTC().Add(time.Duration(dur+15) * time.Minute)

					price := basePrices[sIdx%len(basePrices)]
					if day >= 5 { // weekend boost
						price += 10000
					}

					// Ignore exclusion violations gracefully if any edge overlaps
					_, _ = pool.Exec(ctx, `
						INSERT INTO showtimes (movie_id, studio_id, start_time, end_time, price)
						VALUES ($1, $2, $3, $4, $5)
						ON CONFLICT DO NOTHING
					`, movieID, studioID, startWIB.UTC(), endTime, price)
				}
			}
		}
	}

	// 5. Seed Sample Bookings (paid, used, and expired) if none exist
	var bookingCount int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM bookings`).Scan(&bookingCount); err != nil {
		return fmt.Errorf("count bookings: %w", err)
	}

	if bookingCount == 0 {
		// Pick up to 4 upcoming showtimes
		type stInfo struct {
			ID       int64
			StudioID int64
			Price    int64
		}
		var sts []stInfo
		rows, err := pool.Query(ctx, `
			SELECT id, studio_id, price
			FROM showtimes
			WHERE start_time > now()
			ORDER BY start_time ASC
			LIMIT 4
		`)
		if err == nil {
			for rows.Next() {
				var s stInfo
				if scanErr := rows.Scan(&s.ID, &s.StudioID, &s.Price); scanErr == nil {
					sts = append(sts, s)
				}
			}
			rows.Close()
		}

		for idx, st := range sts {
			// Pick 2 middle seats in row C or D
			type seatRow struct {
				ID         int64
				Multiplier float64
			}
			var picked []seatRow
			sRows, err := pool.Query(ctx, `
				SELECT id, price_multiplier::float8
				FROM seats
				WHERE studio_id = $1 AND is_active = TRUE AND row_label IN ('D', 'E', 'G')
				ORDER BY row_label, seat_number
				LIMIT 2 OFFSET $2
			`, st.StudioID, idx*2)
			if err == nil {
				for sRows.Next() {
					var sr seatRow
					if scanErr := sRows.Scan(&sr.ID, &sr.Multiplier); scanErr == nil {
						picked = append(picked, sr)
					}
				}
				sRows.Close()
			}
			if len(picked) == 0 {
				continue
			}

			var total int64
			for _, p := range picked {
				total += int64(math.Round(float64(st.Price) * p.Multiplier))
			}

			code, _ := pkg.GenerateBookingCode(time.Now().Add(time.Duration(idx) * time.Second))
			code = fmt.Sprintf("%s-%d", code, idx+1)
			token, _ := pkg.GenerateQRToken()

			status := "paid"
			isUsed := false
			var usedAt *time.Time
			if idx == 1 {
				isUsed = true
				t := time.Now().UTC().Add(-10 * time.Minute)
				usedAt = &t
			} else if idx == 3 {
				status = "expired"
				token = ""
			}

			var qrPtr *string
			if token != "" {
				qrPtr = &token
			}

			var bookingID int64
			if status == "paid" {
				err = pool.QueryRow(ctx, `
					INSERT INTO bookings (booking_code, user_id, showtime_id, total_price, status, qr_token, is_used, used_at, expires_at, paid_at, payment_ref)
					VALUES ($1, $2, $3, $4, 'paid', $5, $6, $7, now() + interval '10 minutes', now(), 'SEED-SIM-' || $1)
					RETURNING id
				`, code, customerID, st.ID, total, qrPtr, isUsed, usedAt).Scan(&bookingID)
				if err == nil {
					for _, p := range picked {
						seatPrice := int64(math.Round(float64(st.Price) * p.Multiplier))
						_, _ = pool.Exec(ctx, `
							INSERT INTO booking_seats (booking_id, showtime_id, seat_id, price)
							VALUES ($1, $2, $3, $4)
							ON CONFLICT DO NOTHING
						`, bookingID, st.ID, p.ID, seatPrice)
					}
					_, _ = pool.Exec(ctx, `
						INSERT INTO payments (booking_id, provider, order_id, gross_amount, status, raw_payload)
						VALUES ($1, 'simulation', $2, $3, 'settlement', '{"seeded": true}'::jsonb)
					`, bookingID, code, total)
				}
			} else {
				_, _ = pool.Exec(ctx, `
					INSERT INTO bookings (booking_code, user_id, showtime_id, total_price, status, expires_at)
					VALUES ($1, $2, $3, $4, 'expired', now() - interval '30 minutes')
				`, code, customerID, st.ID, total)
			}
		}
	}

	return nil
}
