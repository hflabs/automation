package jira

var Issue = newIssue()
var EventType = newEventTypes()
var Changelog = newChangelogs()

type Issues struct {
	Status        status        // Статус
	Type          typeIssue     // Тип
	Priority      priority      // Приоритет
	Resolution    resolution    // Результат
	SourceRequest sourceRequest // Источники обращений
	Transitions   transitions   // Возможные переходы статусов
	Fields        fieldsIssue   // Идентификаторы полей
}

func newIssue() Issues {
	return Issues{
		Status:        newStatuses(),
		Type:          newTypes(),
		Priority:      newPriorities(),
		Resolution:    newResolutions(),
		SourceRequest: newSourceRequests(),
		Fields:        newIssueFields(),
		Transitions:   newTransitions(),
	}
}

type sourceRequest struct {
	Messenger  string // Мессенджер
	Mail       string // Почта
	Jira       string // Jira
	Call       string // Звонок
	Monitoring string // Мониторинг
	Colleague  string // Коллега
	Inner      string // Внутреннее
	Unknown    string // Неизвестен
}

func newSourceRequests() sourceRequest {
	return sourceRequest{
		Messenger:  "12674",
		Mail:       "12675",
		Jira:       "12676",
		Call:       "12677",
		Monitoring: "12678",
		Colleague:  "12679",
		Inner:      "12680",
		Unknown:    "12673",
	}
}

type status struct {
	Open                        string // Открытый
	ToDo                        string // К выполнению
	InProgress                  string // В работе
	Reopened                    string // Переоткрыт
	Resolved                    string // Решенные
	ToRelease                   string // To Release
	Closed                      string // Закрыт
	TestingInProgress           string // Testing In Progress
	CRInProgress                string // CR In Progress
	Delay                       string // Отложен
	New                         string // Новый
	Assigned                    string // Назначен
	InProgressHRP               string // В работе
	ResolveSup                  string // Решен
	Confirmed                   string // Подтвержден
	Saved                       string // Сохранен
	RequestInfo                 string // Запрос информации
	Escalation                  string // Эскалация
	Done                        string // Готово
	Out                         string // Выход
	AgreedHRP                   string // Согласовано
	Cancelled                   string // Отменен
	OnApproval                  string // На согласовании
	CRCompleted                 string // CR завершен
	Backlog                     string // Очередь
	Selected                    string // Выбрано
	OfferDone                   string // Сделан оффер
	Rated                       string // Оценено
	CodeReview                  string // Ревью кода
	Deployed                    string // Deployed
	SelectedForDevelopment      string // Selected for Development
	TestReview                  string // Ревью тестирования
	DesignReview                string // Ревью дизайна
	AllOrganizedHRP             string // Всё организовано
	Design                      string // Дизайн
	ReadyForDevelopment         string // Готово к разработке
	ReadyForDevelopmentEK       string // Готова к разработке (ЕК)
	Development                 string // Разработка
	Review                      string // Ревью
	Analytics                   string // Аналитика
	Requirements                string // Ревью требований
	ReadyForTesting             string // Готово к тестированию
	ReadyForTestingEK           string // Готова к тестированию (ЕК)
	Testing                     string // Тестирование
	Documentation               string // Документация
	FirstAnswer                 string // Дан первичный ответ
	NoNeedReaction              string // Не требует реакции
	AssignedInQueue             string // Назначен (в очереди)
	AnsweredButNeedImprovements string // Отвечено, но остались доделки
	AwaitingCustomerResponse    string // Ожидает ответа заказчика
	AwaitingDecisionColleagues  string // Ожидает решения от коллег
	InProgressEK                string // В работе (ЕК)
	NotReady                    string // Не готов
}

func newStatuses() status {
	return status{
		Open:                        "1",
		ToDo:                        "2",
		InProgress:                  "3",
		Reopened:                    "4",
		Resolved:                    "5",
		ToRelease:                   "11920",
		Closed:                      "6",
		TestingInProgress:           "1006",
		CRInProgress:                "10008",
		Delay:                       "10009",
		New:                         "10011",
		Assigned:                    "10012",
		InProgressHRP:               "10013",
		ResolveSup:                  "10014",
		Confirmed:                   "10015",
		Saved:                       "10016",
		RequestInfo:                 "10018",
		Escalation:                  "10019",
		Done:                        "10020",
		Out:                         "10022",
		AgreedHRP:                   "10120",
		Cancelled:                   "10121",
		OnApproval:                  "10220",
		CRCompleted:                 "10320",
		Backlog:                     "10424",
		Selected:                    "10520",
		OfferDone:                   "10425",
		Rated:                       "10620",
		CodeReview:                  "10720",
		Deployed:                    "10820",
		SelectedForDevelopment:      "10920",
		TestReview:                  "11020",
		DesignReview:                "11021",
		AllOrganizedHRP:             "11320",
		Design:                      "11420",
		ReadyForDevelopment:         "11421",
		ReadyForDevelopmentEK:       "12522",
		Development:                 "11422",
		Review:                      "11423",
		Analytics:                   "11520",
		Requirements:                "11521",
		ReadyForTesting:             "11522",
		ReadyForTestingEK:           "12527",
		Testing:                     "11523",
		Documentation:               "11620",
		FirstAnswer:                 "11720",
		NoNeedReaction:              "11820",
		AssignedInQueue:             "11821",
		AnsweredButNeedImprovements: "11822",
		AwaitingCustomerResponse:    "11823",
		AwaitingDecisionColleagues:  "11824",
		InProgressEK:                "11",
		NotReady:                    "12720",
	}
}

type EventTypes struct {
	Created   string // Создано
	Updated   string // Обновлено
	Generic   string // Создано
	Assigned  string // Назначено
	Closed    string // Закрыто
	Commented string // Написан комментарий
}

func newEventTypes() EventTypes {
	return EventTypes{
		Created:   "issue_created",
		Updated:   "issue_updated",
		Generic:   "issue_generic",
		Assigned:  "issue_assigned",
		Closed:    "issue_closed",
		Commented: "issue_commented",
	}
}

type typeIssue struct {
	Bug            string // Ошибка
	NewFeature     string // Новая функциональность
	Task           string // Задача
	Improvement    string // Улучшение
	Epic           string // Эпик
	Learning       string // Обучение
	BusinessGrowth string // Развитие бизнеса
	SupportRequest string // Запрос в поддержку
	SubTask        string // Подзадача
	Instruction    string // Инструкция
	Regression     string // Регрессия
	ReleaseNotes   string // ReleaseNotes
}

func newTypes() typeIssue {
	return typeIssue{
		Bug:            "1",
		NewFeature:     "2",
		Task:           "3",
		Improvement:    "4",
		Epic:           "5",
		Learning:       "10600",
		BusinessGrowth: "10800",
		SupportRequest: "10",
		SubTask:        "10201",
		Instruction:    "11000",
		Regression:     "11003",
		ReleaseNotes:   "11001",
	}
}

type priority struct {
	Blocker  string // Блокирующий
	Critical string // Критический
	Major    string // Серьезный
	Minor    string // Незначительный
	Trivial  string // Тривиальный
}

func newPriorities() priority {
	return priority{
		Blocker:  "1",
		Critical: "2",
		Major:    "3",
		Minor:    "4",
		Trivial:  "5",
	}
}

type resolution struct {
	Fixed      string // Исправленный
	WontFix    string // Не будет исправлено
	NeedBugFix string // Нужен багфикс
}

func newResolutions() resolution {
	return resolution{
		Fixed:      "1",
		WontFix:    "2",
		NeedBugFix: "10300",
	}
}

type Changelogs struct {
	SingleItem singleItem // Что изменилось
}

func newChangelogs() Changelogs {
	return Changelogs{SingleItem: newSingleItem()}
}

type singleItem struct {
	Field changelogField // Поле
}

func newSingleItem() singleItem {
	return singleItem{Field: newChangelogFields()}
}

type changelogField struct {
	Status         string // Статус
	StoryPoints    string // Story Points
	BusinessValue  string // Business Value
	WeightedJob    string // Weighted Job
	Assignee       string // Исполнитель
	ReleaseNotes   string // Ссылка на RN
	Components     string // Компоненты
	DueDate        string // Срок исполнения
	Participants   string // Участники
	Product        string // Продукт/Модуль
	ProductUpdater string // Продукт

	LearnTime               string // Месяц и год обучения
	LearnForWho             string // Для кого еще подходит это обучение?
	LearnWhatLike           string // Что тебе понравилось в обучении?
	LearnWhatUseful         string // Что было полезного/ценного в обучении для тебя?
	LearnWhatBad            string // Было ли что-то, что не понравилось на обучении? Расскажи
	LearnWhatLearned        string // Чему научился(ась)? Что планируешь применять в работе?
	LearnWillRecommend      string // Порекомендуешь ли обучение коллегам?
	LearnPeople             string // Участники обучения
	LearnField              string // Сфера обучения
	LearnLink               string // Ссылка на курс
	LearnPlace              string // Место
	LearnParticipantsHfLabs string // Участники от HFLabs
	LearnSpeakersHfLabs     string // Спикеры от HFLabs
	LearnWhatAbout          string // О чем рассказывали
	LearnNeedToGo           string // Стоит ли идти в следующем году (или можно просто посмотреть видео выступлений)?
	LearnUsefulContacts     string // Полезные контакты или конструктивные диалоги
	LearnMaterialsLink      string // Ссылка на материалы мероприятия
	LearnEndDate            string // Дата окончания обучения
}

func newChangelogFields() changelogField {
	return changelogField{
		Status:         "status",
		StoryPoints:    "Story Points",
		BusinessValue:  "Business Value",
		WeightedJob:    "Weighted Job",
		Assignee:       "assignee",
		ReleaseNotes:   "Release Notes",
		Components:     "components",
		DueDate:        "Срок исполнения",
		Participants:   "Участники",
		Product:        "Продукт/Модуль",
		ProductUpdater: "Продукт",

		LearnTime:               "Месяц и год обучения",
		LearnForWho:             "Для кого еще подходит это обучение?",
		LearnWhatLike:           "Что тебе понравилось в обучении?",
		LearnWhatUseful:         "Что было полезного/ценного в обучении для тебя?",
		LearnWhatBad:            "Было ли что-то, что не понравилось на обучении? Расскажи",
		LearnWhatLearned:        "Чему научился(ась)? Что планируешь применять в работе?",
		LearnWillRecommend:      "Порекомендуешь ли обучение коллегам?",
		LearnPeople:             "Участники обучения",
		LearnField:              "Сфера обучения",
		LearnLink:               "Ссылка на курс",
		LearnPlace:              "Место",
		LearnParticipantsHfLabs: "Участники от HFLabs",
		LearnSpeakersHfLabs:     "Спикеры от HFLabs",
		LearnWhatAbout:          "О чем рассказывали",
		LearnNeedToGo:           "Стоит ли идти в следующем году (или можно просто посмотреть видео выступлений)?",
		LearnUsefulContacts:     "Полезные контакты или конструктивные диалоги",
		LearnMaterialsLink:      "Ссылка на материалы мероприятия",
		LearnEndDate:            "Дата окончания обучения",
	}
}

type transitions struct {
	FromBacklogToRate string // Rate - Анализ задачи на исполняемость, атомарность и нужность. Оценка для получения индекса, по которому сортируется очередь задач
	FromBacklogToDone string // Trash - Закрытие задачи без разработки

	FromRateToSelected string // Plan - Планирование задач в спринт. Будет использоваться, чтобы понимать, успели запланированное в спринт или нет.
	FromRateToBacklog  string // Revert
	FromRateToDone     string // Close - Закрытие задачи без разработки

	FromSelectedToInProgress string // Start - Начало разработки
	FromSelectedToBacklog    string // Revert - Возврат задачи в бэклог
	FromSelectedToDone       string // Close - Закрытие задачи без разработки

	FromInProgressToResolved string // Finish - Окончание разработки
	FromInProgressToBacklog  string // Revert - Возврат задачи в бэклог
	FromInProgressToDelayed  string // Delay - Работа над задачей заблокирована или отложена из-за внешних факторов

	FromResolvedToDone     string // Verify and close - Успешное тестирование
	FromResolvedToSelected string // Reopen - Возврат задачи в разработку, т.к. есть ошибки
	FromResolvedToDelayed  string // Delay - Работа над задачей заблокирована или отложена из-за внешних факторов
	FromResolvedToRelease  string // Verify and Release — Успешное тестирование

	FromDelayedToInProgress string // Start - Начало разработки

	FromCodeReviewToResolved string // Resolved — Резолюция выбрана и ожидает подтверждения автора. Здесь проблемы либо открываются вновь, либо закрываются.

	FromClosedToReopen string // Reopen - Открыть запрос заново
}

func newTransitions() transitions {
	return transitions{
		FromBacklogToRate:        "51",
		FromBacklogToDone:        "171",
		FromRateToSelected:       "61",
		FromRateToBacklog:        "161",
		FromRateToDone:           "141",
		FromSelectedToInProgress: "71",
		FromSelectedToBacklog:    "131",
		FromSelectedToDone:       "141",
		FromInProgressToResolved: "81",
		FromInProgressToBacklog:  "131",
		FromInProgressToDelayed:  "111",
		FromResolvedToDone:       "91",
		FromResolvedToRelease:    "191",
		FromResolvedToSelected:   "101",
		FromResolvedToDelayed:    "111",
		FromDelayedToInProgress:  "71",
		FromCodeReviewToResolved: "5",
		FromClosedToReopen:       "3",
	}
}

type fieldsIssue struct {
	StoryPoints        string // customfield_10083
	BusinessValue      string // customfield_10084
	WeightedJob        string // customfield_12580
	ReleaseNotes       string // customfield_13082
	ReleaseInstruction string // customfield_13081
	Components         string // components
	DueDate            string // duedate
	SLAExpire          string // customfield_16580
	Participants       string // customfield_10380
	Customer           string // customfield_14082
	Tester             string // customfield_15282
	Closer             string // customfield_10010
	Resolution         string // resolution
	Status             string // status
	Created            string // created
	Labels             string // labels
	Assignee           string // assignee
	Reporter           string // reporter

	Summary           string // summary
	Description       string // description
	Priority          string // priority
	Project           string // project
	Type              string // type
	SupportEmailTopic string // customfield_16881
	ProductSup        string // customfield_16880
	ProductUpdater    string // customfield_17981
	AffectedModules   string // customfield_17086
	UpdaterRelease    string // customfield_12780

	LearnTime               string // Месяц и год обучения
	LearnForWho             string // Для кого еще подходит это обучение?
	LearnWhatLike           string // Что тебе понравилось в обучении?
	LearnWhatUseful         string // Что было полезного/ценного в обучении для тебя?
	LearnWhatBad            string // Было ли что-то, что не понравилось на обучении? Расскажи
	LearnWhatLearned        string // Чему научился(ась)? Что планируешь применять в работе?
	LearnWillRecommend      string // Порекомендуешь ли обучение коллегам?
	LearnPeople             string // Участники обучения
	LearnField              string // Сфера обучения
	LearnLink               string // Ссылка на курс
	LearnPlace              string // Место
	LearnParticipantsHfLabs string // Участники от HFLabs
	LearnSpeakersHfLabs     string // Спикеры от HFLabs
	LearnWhatAbout          string // О чем рассказывали
	LearnNeedToGo           string // Стоит ли идти в следующем году (или можно просто посмотреть видео выступлений)?
	LearnUsefulContacts     string // Полезные контакты или конструктивные диалоги
	LearnMaterialsLink      string // Ссылка на материалы мероприятия
	LearnEndDate            string // Дата окончания обучения

	Parent   string // parent
	SubTasks string // subtasks
}

func newIssueFields() fieldsIssue {
	return fieldsIssue{
		StoryPoints:        "customfield_10083",
		BusinessValue:      "customfield_10084",
		WeightedJob:        "customfield_12580",
		ReleaseNotes:       "customfield_13082",
		ReleaseInstruction: "customfield_13081",
		Components:         "components",
		DueDate:            "duedate",
		SLAExpire:          "customfield_16580",
		Participants:       "customfield_10380",
		Customer:           "customfield_14082",
		Tester:             "customfield_15282",
		Closer:             "customfield_10010",
		Resolution:         "resolution",
		Status:             "status",
		Created:            "created",
		Labels:             "labels",
		Assignee:           "assignee",
		Reporter:           "reporter",
		Summary:            "summary",
		Description:        "description",
		Priority:           "priority",
		Project:            "project",
		Type:               "type",
		SupportEmailTopic:  "customfield_16881",
		ProductSup:         "customfield_16880",
		ProductUpdater:     "customfield_17981",
		AffectedModules:    "customfield_17086",
		UpdaterRelease:     "customfield_12780",

		LearnTime:               "customfield_14481",
		LearnForWho:             "customfield_13881",
		LearnWhatLike:           "customfield_14483",
		LearnWhatUseful:         "customfield_13784",
		LearnWhatBad:            "customfield_14484",
		LearnWhatLearned:        "customfield_13880",
		LearnWillRecommend:      "customfield_13882",
		LearnPeople:             "customfield_14480",
		LearnField:              "customfield_14380",
		LearnLink:               "customfield_13782",
		LearnPlace:              "customfield_16980",
		LearnParticipantsHfLabs: "customfield_16981",
		LearnSpeakersHfLabs:     "customfield_16982",
		LearnWhatAbout:          "customfield_16983",
		LearnNeedToGo:           "customfield_16984",
		LearnUsefulContacts:     "customfield_16985",
		LearnMaterialsLink:      "customfield_16986",
		LearnEndDate:            "customfield_17480",

		Parent:   "parent",
		SubTasks: "subtasks",
	}
}
