### TODO
1. History chat with agent - OK
2. Personalization - OK
3. Work with local file

## Первый запуск

В корне проекта создай `config.yaml` и `package_memory.json` по примерам ниже. Для удалённого API задай `API_KEY` в окружении PowerShell или в `.env`. Непустая переменная окружения имеет приоритет. Для `localhost`, `127.0.0.1` и других loopback-адресов, включая `::1`, ключ необязателен. Если ключ задан, CLI отправляет его и локальному серверу.

.env
```.env
API_KEY=......................................................................
```

config.yaml
```yaml
setting:
  message_ai: Write your request >_>?
  bio: I am programmist.
  max_len_messages_in_history: 10 # 5 пар вопрос–ответ

ai:
  model_ai: nvidia/nemotron-3-ultra-550b-a55b:free
  url: https://openrouter.ai/api/v1/chat/completions
  temperature: 1.0
  topP: 0.8
  maxTokens: 2048
  reasoning_effort: none
  seed: 42
  stream: true
  parallel_tool_calls: true
```

package_memory.json
```json
{
  "sentences": [
    "You are an awesome and strict programmer.",
    "Respond in the language I write in.",
    "Write clean, readable, and reliable code.",
    "Point out mistakes directly, without flattery.",
    "Check the code for bugs before answering.",
    "Explain briefly and to the point.",
    "I'm writing an application in Go.",
    "I need a beautiful interface, in Go only.",
    "No web frontend: only Go libraries.",
    "I use Ollama and cloud models.",
    "Your answers must be in Russian"
  ]
}
```

Запусти из корня проекта в PowerShell.

```powershell
go run ./cmd
```

Введи вопрос и нажми Enter. Пустая строка возвращает приглашение. Во время запроса или ожидания повтора Ctrl+C отменяет операцию. Команды `/exit`, `/quit` и конец ввода завершают сеанс с кодом 0. Ошибки запуска и чтения stdin дают код 1.

## Как читать конфигурацию

- `ai.url` задаёт полный адрес HTTP(S) для OpenAI-совместимого Chat Completions API. В `ai.model_ai` укажи непустое имя модели.
- `setting.bio` допускает до 400 байт UTF-8 включительно. Например, 400 букв `a` или 200 букв `я`. Ещё одна такая буква превысит лимит.
- `setting.max_len_messages_in_history` считает отдельные сообщения. При 0 и −1 история без ограничения. Значения от 2 сохраняют последние полные пары. При 5 останутся четыре сообщения. Значения 1 и меньше −1 вызывают ошибку при запуске.
- При `stream: true` CLI сразу печатает фрагменты из SSE. Завершение обозначается `data: [DONE]`. При обрыве уже напечатанный текст остаётся на экране, а история сохраняет только завершённые пары. При `stream: false` CLI печатает готовый ответ и сохраняет его в `logs/answer.txt`.
- При HTTP 429 доступно до трёх попыток. Заголовок `Retry-After` задаёт секунды или HTTP-дату. Запасная задержка составляет 60 секунд. На один HTTP-запрос отведена минута, на все попытки вместе с ожиданием — три минуты.

Чтобы собрать ответы в файл, запусти `go run ./cmd > answers.txt`. Приглашения и диагностика идут в stderr и остаются в терминале.

## Тесты

Выполняй команды из корня проекта. Версия Go указана в `go.mod`. Серверы для тестов запускаются локально через `httptest`. Тесты используют временные файлы и фиктивный ключ.

```powershell
go test ./...
go test -v -count=1 ./...
go vet ./...
```

Первая команда проверяет все пакеты. Вторая показывает каждый сценарий (`-v`) и повторяет проверки без кэша результатов (`-count=1`). Третья ищет подозрительные конструкции в коде, например ошибки вызова `errors.As`.

| Файл | Что проверяет | Какой сбой поймает |
| --- | --- | --- |
| [main_test.go](cmd/main_test.go) | Запускает CLI дочерним процессом, подаёт строки на stdin и читает stdout, stderr и код выхода | Дублирование ответа, запрос на пустую строку, успешный выход при повреждённом YAML или слишком длинной строке |
| [config_test.go](internal/bootstrap/config_test.go) | Подставляет временные настройки и ключи | Неверный приоритет ключа, недопустимый URL, ошибка на границе 400 байт или неверный лимит истории |
| [net_test.go](internal/netR/net_test.go) | Подменяет HTTP-транспорт и отслеживает вызов `Close`, разбирает задержки | Утечка тела ошибки, закрытие успешного ответа до чтения, неверный разбор даты |
| [router_test.go](internal/router/router_test.go) | Имитирует поток и повторы после 429. Время в `synctest` виртуальное | Запись обрывка в историю, лишняя попытка, потеря последней ошибки или игнорирование отмены |
| [history_test.go](internal/brain/history_test.go) | Добавляет три пары и сравнивает порядок после обрезки | Потеря вопроса или перестановка сообщений |
| [file_test.go](internal/tools/file_test.go) | Ищет файл в родительской папке и подставляет одноимённый каталог | Случайная загрузка чужого конфига при ошибке в текущей папке |

### Как разобрать один тест

```powershell
go test -v -count=1 ./internal/router -run '^TestStreamHistory$/^eof$'
```

Сервер отправляет текст `hi` и закрывает соединение до `[DONE]`. Тест ожидает ошибку и пустую историю. Поэтому `PASS` здесь означает, что CLI распознал обрыв. При `FAIL` найди строку с именем файла и номером строки. Там указано, какое условие нарушено. Метка `[no test files]` у `internal/models` означает, что в этом пакете нет собственных тестов.
