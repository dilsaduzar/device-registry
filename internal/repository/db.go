package repository

// Bu dosyada olacaklar:
// - Connect(ctx, databaseURL): pgxpool oluşturur ve Ping ile doğrular.
// - Migrate(databaseURL): golang-migrate ile migrations/ klasörünü uygular
//   (istersen migrations'ı embed.FS ile binary'ye gömebilirsin).
