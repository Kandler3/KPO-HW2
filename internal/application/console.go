package application

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"go.uber.org/dig"

	"kpohw2/internal/commands"
	"kpohw2/internal/commands/scenarios"
	"kpohw2/internal/di"
	"kpohw2/internal/domain/entity"
	"kpohw2/internal/domain/factory"
	"kpohw2/internal/domain/service"

	"github.com/google/uuid"
)

type Application struct {
	in   *bufio.Reader
	out  io.Writer
	err  io.Writer
	cont *dig.Container
}

func New(in io.Reader, out io.Writer, err io.Writer) *Application {
	return &Application{in: bufio.NewReader(in), out: out, err: err}
}

func (a *Application) Run() error {
	storage, dbPath, err := a.promptStorage()
	if err != nil {
		return err
	}
	container, err := di.BuildContainer(di.Options{Storage: storage, DBPath: dbPath})
	if err != nil {
		return err
	}
	a.cont = container
	return a.mainLoop()
}

func (a *Application) promptStorage() (string, string, error) {
	fmt.Fprintln(a.out, "Выберите источник данных: 1) memory  2) sqlite-proxy")
	for {
		fmt.Fprint(a.out, "> ")
		line, err := a.readLine()
		if err != nil {
			return "", "", err
		}
		line = strings.TrimSpace(strings.ToLower(line))
		switch line {
		case "1", "memory":
			return "memory", "", nil
		case "2", "sqlite-proxy", "sqlite":
			fmt.Fprint(a.out, "Путь к SQLite файлу (например, ./fin.db): ")
			p, err := a.readLine()
			if err != nil {
				return "", "", err
			}
			p = strings.TrimSpace(p)
			if p == "" {
				return "", "", errors.New("путь к БД не может быть пустым")
			}
			// Try create file if not exists
			if _, err := os.Stat(p); os.IsNotExist(err) {
				f, cerr := os.Create(p)
				if cerr == nil {
					_ = f.Close()
				}
			}
			return "sqlite-proxy", p, nil
		default:
			fmt.Fprintln(a.out, "Неизвестный выбор. Введите 1 или 2.")
		}
	}
}

func (a *Application) mainLoop() error {
	for {
		fmt.Fprintln(a.out, "\nГлавное меню:")
		fmt.Fprintln(a.out, "1) Объекты")
		fmt.Fprintln(a.out, "2) Статистика")
		fmt.Fprintln(a.out, "3) Импорт")
		fmt.Fprintln(a.out, "4) Экспорт")
		fmt.Fprintln(a.out, "0) Выход")
		fmt.Fprint(a.out, "> ")
		choice, err := a.readLine()
		if err != nil {
			return err
		}
		switch strings.TrimSpace(choice) {
		case "1":
			if err := a.menuObjects(); err != nil {
				fmt.Fprintln(a.err, err)
			}
		case "2":
			if err := a.menuStats(); err != nil {
				fmt.Fprintln(a.err, err)
			}
		case "3":
			if err := a.menuImport(); err != nil {
				fmt.Fprintln(a.err, err)
			}
		case "4":
			if err := a.menuExport(); err != nil {
				fmt.Fprintln(a.err, err)
			}
		case "0":
			return nil
		default:
			fmt.Fprintln(a.out, "Неверный выбор")
		}
	}
}

func (a *Application) menuObjects() error {
	for {
		fmt.Fprintln(a.out, "\nОбъекты:")
		fmt.Fprintln(a.out, "1) Аккаунты")
		fmt.Fprintln(a.out, "2) Категории")
		fmt.Fprintln(a.out, "3) Транзакции")
		fmt.Fprintln(a.out, "0) Назад")
		fmt.Fprint(a.out, "> ")
		choice, err := a.readLine()
		if err != nil {
			return err
		}
		switch strings.TrimSpace(choice) {
		case "1":
			if err := a.menuAccounts(); err != nil {
				return err
			}
		case "2":
			if err := a.menuCategories(); err != nil {
				return err
			}
		case "3":
			if err := a.menuOperations(); err != nil {
				return err
			}
		case "0":
			return nil
		default:
			fmt.Fprintln(a.out, "Неверный выбор")
		}
	}
}

func (a *Application) menuAccounts() error {
	for {
		fmt.Fprintln(a.out, "\nАккаунты:")
		fmt.Fprintln(a.out, "1) Создать")
		fmt.Fprintln(a.out, "2) Список")
		fmt.Fprintln(a.out, "3) Обновить")
		fmt.Fprintln(a.out, "4) Удалить")
		fmt.Fprintln(a.out, "0) Назад")
		fmt.Fprint(a.out, "> ")
		choice, err := a.readLine()
		if err != nil {
			return err
		}
		switch strings.TrimSpace(choice) {
		case "1":
			name := a.promptString("Название: ")
			bal := a.promptInt64("Начальный баланс (в минорных единицах): ")
			var fac *factory.Factory
			var svc *service.AccountFacade
			if err := a.cont.Invoke(func(f *factory.Factory, s *service.AccountFacade) { fac, svc = f, s }); err != nil {
				return err
			}
			cmd := scenarios.AccountAddCommand{Facade: svc, Factory: fac, Name: name, Balance: bal, Out: a.out}
			if err := commands.WithTiming("account:add", a.out, cmd).Execute(); err != nil {
				fmt.Fprintln(a.err, err)
			}
		case "2":
			var svc *service.AccountFacade
			if err := a.cont.Invoke(func(s *service.AccountFacade) { svc = s }); err != nil {
				return err
			}
			cmd := scenarios.AccountListCommand{Facade: svc, Out: a.out}
			if err := commands.WithTiming("account:list", a.out, cmd).Execute(); err != nil {
				fmt.Fprintln(a.err, err)
			}
		case "3":
			id := a.promptUUID("ID аккаунта: ")
			name := a.promptString("Новое название: ")
			bal := a.promptInt64("Новый баланс: ")
			var svc *service.AccountFacade
			if err := a.cont.Invoke(func(s *service.AccountFacade) { svc = s }); err != nil {
				return err
			}
			acc := &entity.BankAccount{ID: id, Name: name, Balance: bal}
			if err := svc.Update(acc); err != nil {
				fmt.Fprintln(a.err, err)
			}
		case "4":
			id := a.promptUUID("ID аккаунта: ")
			var svc *service.AccountFacade
			if err := a.cont.Invoke(func(s *service.AccountFacade) { svc = s }); err != nil {
				return err
			}
			if err := svc.Delete(id); err != nil {
				fmt.Fprintln(a.err, err)
			}
		case "0":
			return nil
		default:
			fmt.Fprintln(a.out, "Неверный выбор")
		}
	}
}

func (a *Application) menuCategories() error {
	for {
		fmt.Fprintln(a.out, "\nКатегории:")
		fmt.Fprintln(a.out, "1) Создать")
		fmt.Fprintln(a.out, "2) Список")
		fmt.Fprintln(a.out, "3) Обновить")
		fmt.Fprintln(a.out, "4) Удалить")
		fmt.Fprintln(a.out, "0) Назад")
		fmt.Fprint(a.out, "> ")
		choice, err := a.readLine()
		if err != nil {
			return err
		}
		switch strings.TrimSpace(choice) {
		case "1":
			typeStr := strings.ToLower(a.promptString("Тип (income|expense): "))
			name := a.promptString("Название: ")
			var t entity.CategoryType
			if typeStr == string(entity.CategoryTypeIncome) {
				t = entity.CategoryTypeIncome
			} else {
				t = entity.CategoryTypeExpense
			}
			var fac *factory.Factory
			var svc *service.CategoryFacade
			if err := a.cont.Invoke(func(f *factory.Factory, s *service.CategoryFacade) { fac, svc = f, s }); err != nil {
				return err
			}
			c, err := fac.NewCategory(t, name)
			if err != nil {
				fmt.Fprintln(a.err, err)
				break
			}
			if err := svc.Create(c); err != nil {
				fmt.Fprintln(a.err, err)
			} else {
				fmt.Fprintf(a.out, "Создана категория %s\t%s\t%s\n", c.ID.String(), string(c.Type), c.Name)
			}
		case "2":
			var svc *service.CategoryFacade
			if err := a.cont.Invoke(func(s *service.CategoryFacade) { svc = s }); err != nil {
				return err
			}
			cats, err := svc.List()
			if err != nil {
				fmt.Fprintln(a.err, err)
				break
			}
			for _, c := range cats {
				fmt.Fprintf(a.out, "%s\t%s\t%s\n", c.ID.String(), string(c.Type), c.Name)
			}
		case "3":
			id := a.promptUUID("ID категории: ")
			typeStr := strings.ToLower(a.promptString("Новый тип (income|expense): "))
			name := a.promptString("Новое название: ")
			var t entity.CategoryType
			if typeStr == string(entity.CategoryTypeIncome) {
				t = entity.CategoryTypeIncome
			} else {
				t = entity.CategoryTypeExpense
			}
			var svc *service.CategoryFacade
			if err := a.cont.Invoke(func(s *service.CategoryFacade) { svc = s }); err != nil {
				return err
			}
			cat := &entity.Category{ID: id, Type: t, Name: name}
			if err := svc.Update(cat); err != nil {
				fmt.Fprintln(a.err, err)
			}
		case "4":
			id := a.promptUUID("ID категории: ")
			var svc *service.CategoryFacade
			if err := a.cont.Invoke(func(s *service.CategoryFacade) { svc = s }); err != nil {
				return err
			}
			if err := svc.Delete(id); err != nil {
				fmt.Fprintln(a.err, err)
			}
		case "0":
			return nil
		default:
			fmt.Fprintln(a.out, "Неверный выбор")
		}
	}
}

func (a *Application) menuOperations() error {
	for {
		fmt.Fprintln(a.out, "\nТранзакции:")
		fmt.Fprintln(a.out, "1) Создать")
		fmt.Fprintln(a.out, "2) Список по аккаунту")
		fmt.Fprintln(a.out, "3) Удалить")
		fmt.Fprintln(a.out, "0) Назад")
		fmt.Fprint(a.out, "> ")
		choice, err := a.readLine()
		if err != nil {
			return err
		}
		switch strings.TrimSpace(choice) {
		case "1":
			accID := a.promptUUID("ID аккаунта: ")
			catID := a.promptUUID("ID категории: ")
			typeStr := strings.ToLower(a.promptString("Тип (income|expense): "))
			var t entity.OperationType
			if typeStr == string(entity.OperationTypeIncome) {
				t = entity.OperationTypeIncome
			} else {
				t = entity.OperationTypeExpense
			}
			amount := a.promptInt64("Сумма (в минорных единицах, >0): ")
			date := a.promptDate("Дата (YYYY-MM-DD): ")
			desc := a.promptString("Описание: ")
			var fac *factory.Factory
			var svc *service.OperationFacade
			if err := a.cont.Invoke(func(f *factory.Factory, s *service.OperationFacade) { fac, svc = f, s }); err != nil {
				return err
			}
			cmd := scenarios.OperationAddCommand{
				Facade: svc, Factory: fac, AccountID: accID, CategoryID: catID, Type: t, Amount: amount, Date: date, Description: desc, Out: a.out,
			}
			if err := commands.WithTiming("operation:add", a.out, cmd).Execute(); err != nil {
				fmt.Fprintln(a.err, err)
			}
		case "2":
			accID := a.promptUUID("ID аккаунта: ")
			var svc *service.OperationFacade
			if err := a.cont.Invoke(func(s *service.OperationFacade) { svc = s }); err != nil {
				return err
			}
			cmd := scenarios.OperationListByAccountCommand{Facade: svc, AccountID: accID, Out: a.out}
			if err := commands.WithTiming("operation:list", a.out, cmd).Execute(); err != nil {
				fmt.Fprintln(a.err, err)
			}
		case "3":
			id := a.promptUUID("ID операции: ")
			var svc *service.OperationFacade
			if err := a.cont.Invoke(func(s *service.OperationFacade) { svc = s }); err != nil {
				return err
			}
			cmd := scenarios.OperationDeleteCommand{Facade: svc, ID: id}
			if err := commands.WithTiming("operation:delete", a.out, cmd).Execute(); err != nil {
				fmt.Fprintln(a.err, err)
			}
		case "0":
			return nil
		default:
			fmt.Fprintln(a.out, "Неверный выбор")
		}
	}
}

func (a *Application) menuStats() error {
	for {
		fmt.Fprintln(a.out, "\nСтатистика:")
		fmt.Fprintln(a.out, "1) Баланс (delta) за период")
		fmt.Fprintln(a.out, "0) Назад")
		fmt.Fprint(a.out, "> ")
		choice, err := a.readLine()
		if err != nil {
			return err
		}
		switch strings.TrimSpace(choice) {
		case "1":
			from := a.promptDate("От (YYYY-MM-DD): ")
			to := a.promptDate("До (YYYY-MM-DD): ")
			var svc *service.AnalyticsFacade
			if err := a.cont.Invoke(func(s *service.AnalyticsFacade) { svc = s }); err != nil {
				return err
			}
			cmd := scenarios.AnalyticsDeltaCommand{Facade: svc, From: from, To: to, Out: a.out}
			if err := commands.WithTiming("analytics:delta", a.out, cmd).Execute(); err != nil {
				fmt.Fprintln(a.err, err)
			}
		case "0":
			return nil
		default:
			fmt.Fprintln(a.out, "Неверный выбор")
		}
	}
}

func (a *Application) menuImport() error {
	format := strings.ToLower(a.promptString("Формат (csv|json|yaml): "))
	path := a.promptString("Путь к файлу импорта: ")
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var svc *service.ImportFacade
	if err := a.cont.Invoke(func(s *service.ImportFacade) { svc = s }); err != nil {
		return err
	}
	cmd := scenarios.ImportCommand{Facade: svc, Format: format, In: f}
	return commands.WithTiming("import", a.out, cmd).Execute()
}

func (a *Application) menuExport() error {
	format := strings.ToLower(a.promptString("Формат (csv|json|yaml): "))
	path := a.promptString("Путь для сохранения экспорта: ")
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var svc *service.ExportFacade
	if err := a.cont.Invoke(func(s *service.ExportFacade) { svc = s }); err != nil {
		return err
	}
	cmd := scenarios.ExportCommand{Facade: svc, Format: format, Out: f}
	return commands.WithTiming("export", a.out, cmd).Execute()
}

func (a *Application) readLine() (string, error) {
	line, err := a.in.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

func (a *Application) promptString(prompt string) string {
	fmt.Fprint(a.out, prompt)
	line, _ := a.readLine()
	return strings.TrimSpace(line)
}

func (a *Application) promptInt64(prompt string) int64 {
	for {
		fmt.Fprint(a.out, prompt)
		line, _ := a.readLine()
		line = strings.TrimSpace(line)
		if v, err := strconv.ParseInt(line, 10, 64); err == nil {
			return v
		}
		fmt.Fprintln(a.out, "Введите целое число")
	}
}

func (a *Application) promptUUID(prompt string) uuid.UUID {
	for {
		fmt.Fprint(a.out, prompt)
		line, _ := a.readLine()
		id, err := uuid.Parse(strings.TrimSpace(line))
		if err == nil {
			return id
		}
		fmt.Fprintln(a.out, "Неверный UUID")
	}
}

func (a *Application) promptDate(prompt string) time.Time {
	for {
		fmt.Fprint(a.out, prompt)
		line, _ := a.readLine()
		d, err := time.Parse("2006-01-02", strings.TrimSpace(line))
		if err == nil {
			return d
		}
		fmt.Fprintln(a.out, "Неверный формат даты, используйте YYYY-MM-DD")
	}
}
