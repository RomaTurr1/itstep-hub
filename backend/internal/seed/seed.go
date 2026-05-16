package seed

import (
	"log"

	"github.com/itstep-hub/backend/internal/models"
	"github.com/itstep-hub/backend/internal/repository"
	"github.com/itstep-hub/backend/internal/utils"
)

func Run(sql *repository.SQLRepository) {
	var count int64
	sql.DB.Model(&models.User{}).Count(&count)
	if count > 0 {
		return
	}

	log.Println("Seeding demo data...")

	adminPass, _ := utils.HashPassword("admin123")
	studentPass, _ := utils.HashPassword("student123")

	admin := models.User{
		Email: "admin@itstep.local", Password: adminPass,
		FirstName: "Админ", LastName: "ITSTEP", Role: models.RoleAdmin,
		GroupName: "—", Course: 0, Direction: "Администрация",
		Bio: "Администратор платформы", Interests: "модерация, новости",
	}
	students := []models.User{
		{
			Email: "anna@itstep.local", Password: studentPass,
			FirstName: "Анна", LastName: "Коваленко", GroupName: "П-31", Course: 2,
			Direction: "Разработка ПО", Bio: "Люблю фронтенд и дизайн",
			Interests: "React, UI/UX, фотография",
		},
		{
			Email: "ivan@itstep.local", Password: studentPass,
			FirstName: "Иван", LastName: "Петров", GroupName: "П-31", Course: 2,
			Direction: "Разработка ПО", Bio: "Go и backend",
			Interests: "Golang, алгоритмы, киберспорт",
		},
		{
			Email: "maria@itstep.local", Password: studentPass,
			FirstName: "Мария", LastName: "Сидорова", GroupName: "Д-21", Course: 1,
			Direction: "Дизайн", Bio: "Новичок в колледже, ищу кружки",
			Interests: "иллюстрация, аниме, клуб рисования",
		},
	}

	_ = sql.CreateUser(&admin)
	for i := range students {
		_ = sql.CreateUser(&students[i])
	}

	clubs := []models.Club{
		{Name: "RoboStep", Description: "Робототехника и Arduino", Schedule: "Вт, Чт 15:00", Contact: "teacher.robot@itstep.local"},
		{Name: "CodeClub", Description: "Соревнования по программированию", Schedule: "Пн 16:30", Contact: "teacher.code@itstep.local"},
		{Name: "ArtSpace", Description: "Рисование и цифровой арт", Schedule: "Ср 14:00", Contact: "teacher.art@itstep.local"},
		{Name: "English Speaking", Description: "Разговорный английский", Schedule: "Пт 13:00", Contact: "teacher.en@itstep.local"},
	}
	for i := range clubs {
		_ = sql.CreateClub(&clubs[i])
	}
	_ = sql.JoinClub(1, 2)
	_ = sql.JoinClub(2, 2)
	_ = sql.JoinClub(3, 4)

	news := []models.News{
		{Title: "Добро пожаловать в ITSTEP Hub", Content: "Новая платформа для студентов: лента, клубы, навигация и чат.", Category: models.NewsCategoryNews, AuthorID: 1},
		{Title: "Хакатон 2026", Content: "Регистрация открыта до 1 июня. Команды 2–4 человека.", Category: models.NewsCategoryEvent, AuthorID: 1},
		{Title: "Сдать проекты до 20 мая", Content: "Дедлайн по сессионным проектам — не пропустите!", Category: models.NewsCategoryDeadline, AuthorID: 1},
		{Title: "Изменение расписания", Content: "В понедельник пары переносятся на 10:00.", Category: models.NewsCategoryAnnounce, AuthorID: 1},
	}
	for i := range news {
		_ = sql.CreateNews(&news[i])
	}

	nav := []models.NavigationItem{
		{Category: models.NavClubs, Title: "Все кружки", Description: "Список клубов и расписание встреч", Link: "/clubs", SortOrder: 1},
		{Category: models.NavSchedule, Title: "Расписание занятий", Description: "Актуальное расписание групп", Link: "https://schedule.itstep.example", SortOrder: 1},
		{Category: models.NavContacts, Title: "Деканат", Description: "Вопросы по документам и переводам", Contact: "dean@itstep.local", SortOrder: 1},
		{Category: models.NavContacts, Title: "Техподдержка Wi‑Fi", Description: "Проблемы с сетью в кампусе", Contact: "support@itstep.local", SortOrder: 2},
		{Category: models.NavStaff, Title: "Найти преподавателя", Description: "Контакты кураторов и преподавателей", Link: "/search?type=users", SortOrder: 1},
		{Category: models.NavActivities, Title: "Мероприятия", Description: "Хакатоны, дни открытых дверей", Link: "/news", SortOrder: 1},
	}
	for i := range nav {
		_ = sql.DB.Create(&nav[i]).Error
	}

	posts := []models.Post{
		{UserID: 2, Content: "Кто идёт на хакатон? Собираем команду из П-31 🚀"},
		{UserID: 3, Content: "Сегодня разобрал middleware в Gin — наконец-то понял цепочку!"},
		{UserID: 4, Content: "Первый день в ArtSpace — очень круто, советую новичкам!"},
	}
	for i := range posts {
		_ = sql.CreatePost(&posts[i])
	}

	_ = sql.CreateFriendship(&models.Friendship{RequesterID: 2, AddresseeID: 3, Status: models.FriendAccepted})
	_ = sql.CreateFriendship(&models.Friendship{RequesterID: 4, AddresseeID: 2, Status: models.FriendPending})

	log.Println("Seed complete. Demo: admin@itstep.local / admin123, anna@itstep.local / student123")
}
