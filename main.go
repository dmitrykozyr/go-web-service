// В терминале выполняем: go mod init example.com/go-web-service
// Команда создает:
// - go-модуль в текущей папке
// - файл go.mod, где хранится имя модуля, версия go и информация об зависимостях проекта
// example.com - это имя модуля, что используется при импорте пакетов

package main

// Подключение библиотек
import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

// Структура с форматом ответа про состояние приложения
type HealthResponse struct {
	Status  string `json:"status"`
	AppMode string `json:"app_mode"`
}

func main() {
	// Получаем порт
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Используем режим development
	appMode := os.Getenv("APP_MODE")
	if appMode == "" {
		appMode = "development"
	}

	// Создаем маршрутизатор
	mux := http.NewServeMux()

	// Добавляем в маршрутизатор адрес главной страницы, которая будет возвращать текстовое сообщение
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Проверяем путь запроса
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, "Go-сервис версии 1.1 работает в Docker")
	})

	// Добавляем в маршрутизатор адрес страницы с информацией об текущем режиме работы
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")

		// Задаем структуру полей в json
		response := HealthResponse{
			Status:  "ok",
			AppMode: appMode,
		}

		if err := json.NewEncoder(w).Encode(response); err != nil {
			log.Printf("Не удалось создать ответ: %v", err)
		}
	})

	// Сервис будет принимать запросы на всех сетевых интерфейсах
	address := ":" + port
	log.Printf("Сервис запущен на порту %s", port)
	log.Printf("Режим приложения %s", appMode)

	// Запустим http-сервер, передав ему наш маршрутизатор
	if err := http.ListenAndServe(address, mux); err != nil {
		// Если сервер не сможет запуститься или завершится с ошибкой - она выведется здесь
		log.Fatal(err)
	}
}

// Для запуска выполняем в терминале: go run .
// В браузере открываем адреса
// - http://localhost:8080
// - http://localhost:8080/health
// Для остановки выбрать окно терминала и нажать Ctrl + C

// =============================================================================
// DOCKER
// =============================================================================
// Создание docker-image
// docker build --platform linux/amd64 -t go-web-service:1.0 .

// Запуск контейнера из image
// docker run --name go-service -p 8080:8080 -e APP_MODE=production go-web-service:1.0

// В DockerHub создаем репозиторий с именем go-service

// Здесь в терминале выполняем, чотбы залогиниться в DockerHub:
// docker login

// Даем образу имя (dockeredukozyr - имя аккаунта в DockerHub)
// docker tag go-web-service:1.0 dockeredukozyr/go-service:1.0

// Пушим image в DockerHub
// docker push dockeredukozyr/go-service:1.0

// =============================================================================
// НАЧАЛО CMD
// =============================================================================

// Установка kubectl для Kubernetes, в cmd вводим:
// winget install -e --id Kubernetes.kubectl
// winget install -e --id Kubernetes.kind

// Проверить версии
// kubectl version --client
// kind --version

// Запускаем докер и в cmd выполняем:
// kind create cluster --name devops-course --wait 60s

// =============================================================================
// КОНЕЦ CMD
// =============================================================================

// Проверка соединения и статусов
// kubectl config current-context
// kubectl cluster-info
// kubectl get nodes
// kubectl get pods -A

// =============================================================================
// NGINX
// =============================================================================
// Запуск Nginx
// kubectl run nginx-demo --image=nginx:alpine --port=80

// Проверяем статус - во время установки будет ContainerCreating, а после завершения Running:
// kubectl get pods

// Чтобы зайти на свое приложение через браузер - делаем перенаправление порта:
// kubectl port-forward pod/nginx-demo 8080:80
// После этого сможем найти в nginx в браузере по адресу http://localhost:8080/
// Для выхода в терминале жмем Ctrl+C

// =============================================================================
// DEPLOYMENT
// =============================================================================
// В Kubernetes не создают Pod вручную
// Вместо этого используют Deployment, где указываем:
// - какой образ использовать
// - сколько копий приложений запустить

// Создадим файл deployment.yaml, чтобы указать, как Kubernetes будет запускать приложение
// Когда файл заполнен, создаем Deployment (-f указывает, из какого файла брать инструкцию):
// kubectl apply -f deployment.yaml

// Список Deployments
// kubectl get deployments

// Список Replicas
// kubectl get replicasets

// Список Pods
// kubectl get pods -o wide

// Список Pods, отфильтрованный по тегу
// kubectl get pods -l app=go-web-service

// Показать желаемое состояние системы, которое Kubernetes будет поддерживать
// kubectl describe deployment go-web-service

// Для тестирования доступности сервиса из браузера временно перенаправим порт
// kubectl port-forward deployment/go-web-service 8080:8080
// Проверяем в браузере, что сервис работает http://localhost:8080/health
// Выключаем перенаправление кнопками Ctrl + C

// =============================================================================
// ОБНОВЛЕНИЕ СЕРВИСА
// =============================================================================
// Обновим сервис - изменим текст, который выводим на экран
// Создадим новый образ с версией 1.1
// docker build --platform linux/amd64 -t dockeredukozyr/go-service:1.1 .

// Отправим образ с версией 1.1 в DockerHub
// docker push dockeredukozyr/go-service:1.1

// В файле deployment.yaml меняем тег образа с 1.0 на 1.1
// Обновляем Deployment
// kubectl apply -f deployment.yaml
// Тестируем через port-forward

// =============================================================================
// SERVICE
// =============================================================================
// У Kubernetes есть три типа Service:
// - ClusterIP
//	 Дает приложению адрес внутри кластера
//	 Подходит для связи между компонентами внутри кластера
// - NodePort
//	 Позволяет подключаться к приложению снаружи
// - LoadBalancer
//	 Так-же позволяет подключаться к приложению снаружи

// =============================================================================
// SERVICE ClusterIP
// =============================================================================
// Создадим Service, для этого создадаим файл service.yaml
// Заполняем файл и применяем изменения
// kubectl apply -f service.yaml

// Проверяем, чот Service появился (две аналогичные команды):
// kubectl get services
// kubectl get svc

// Для тестирования запустим временный Pod с именем network-test
// Внутри него запустим wget
// restart=Never - не перезапускать контейнер после завершения
// rm - удаляет тестовый под после окончания работы
// it - позволяет заупстить команду с интерактивным подключением
// -- - то что идет после двух дефисов - это команда, которую нужно выполнить внутри контейнера
// Внутри кластера есть DNS, поэтому можно обращаться к приложению по имени, а не по IP
// kubectl run network-test --image=busybox:1.36 --restart=Never --rm -it -- wget -qO- http://go-web-service

// Какие адреса Pods связаны с нашим Service
// kubectl get endpointslices -l kubernetes.io/service-name=go-web-service

// Для тестирвоания теперь обратимся к приложению с компьютера через браузер, а не терминал
// Используем перенаправление порта и теперь указываем не конкретный Pod, а Service
// kubectl port-forward service/go-web-service 8080:80
// В браузере открываем http://localhost:8080/
// Выключем перенаправление через Ctrl + C

// =============================================================================
// SERVICE NodePort
// =============================================================================
// Выделяет порт на узлах кластера
// и направляет поступающие запросы к Pods нашего приложения

// =============================================================================
// SERVICE LoadBalancer
// =============================================================================
// Балансировщий получает сообщение от внешних пользователей и передает их приложению в кластере
// Сам Kubernetes его ен создает

// =============================================================================
// INGRESS
// =============================================================================
// Service помогает направлять запросы к Pods,
// а Ingress описывает правила доступа к приложению через http/https
// Запрос в Kubernetes идет так: DNS -> Внешний IP -> Ingress-контроллер -> Service -> Приложение

// =============================================================================
// СЕКРЕТЫ
// =============================================================================
// Сейчас переменные POST и APP_MODE записаны в Deployment
// Но на разных средах (Dev, Prod) их значения могут отличаться, а Docker-образ не меняется
// в Kubernetes есть:
// - configmap - для параметров
// - secret - для паролей и токенов
// Их можно подключить к контейнеру и передавать как переменные окружения

// Создадим configmap.yaml и перенесем туда значения из Deployment
// Создадим secret.yaml
// В Secret данные не зашифрованы, а преобразованы в Base64
// Нужно дополнительно:
// - ограничить доступ к секретам
// - настроить шифрование
// Для тестирования изменим Deployment, затем применим изменения в таком порядке:
// kubectl apply -f configmap.yaml
// kubectl apply -f secret.yaml
// kubectl apply -f deployment.yaml
// kubectl rollout status deployment/go-web-service
// kubectl port-forward service/go-web-service 8080:80
// В браузере http://localhost:8080/health
// Ctrl + C

// Если изменить значение в configmap, для их применения в уже запущенном приложении нужно:
// - применить обновленный configmap
//   kubectl apply -f configmap.yaml
// - перезапускаем pods через depolyment
//   kubectl rollout restart deployment/go-web-service
//   kubectl rollout status deployment/go-web-service

// Смотрим секреты
// kubectl get secret go-web-service-secret
// Смотрим полную информацию по секретам без самих значений
// kubectl describe secret go-web-service-secret

// =============================================================================
// ФАЙЛЫ И ДАННЫЕ, ТОМА (VOLUME)
// =============================================================================
// Приложение может создавать файлы
// Если хранить их только в файловой системе контейнера, то они могут потеряться при смене контейнера
// Для этого используют тома (Volume)
// Том подключается к Pod, а внутри контейнера становится доступен как каталог
// Типы томов:
// - emptyDir - подходит для временных файлов
//   и позволяет контейнерам одного Pod обмениватся данными
//   Переживет удаление отдельного контейнера внутри Pod, но удаляется, если удалить Pod
// - с PVC данные остаются и при пересоздании Pod
//   PV - ресурс, который предоставляет хранилище
//   PVC - запрос приложения к этому хранилищу
//   В PVC описываем режим доступа и сколько нужно места,
//   а Kubernetes связывает этот запрос с подходящим томом

//   StorageClass описывает тип хранилища и способ его выделния в PVC
//   При наличии нцжного компонента Kubernetes выделяет том на основании PVC и выбранного StorageClass

//   PVC не гарантирует сохранность данных после удаления кластера

// Посмотрим, какие классы хранилища доступны в нашем кластере
// kubectl get storageclass
// Создадим pvc.yaml, заполним его, применим и посомтрим состояние
// kubectl apply -f pvc.yaml
// kubectl get pvc demo-data

// Создаим новый Pod, опишем его в файле storage-pod.yaml,
// чтобы потом записать файл и проверить, сохранится-ли он
// kubectl apply -f storage-pod.yaml
// В нем работает цикл, поэтому дожидаемся его готовности
// kubectl wait --for=condition=Ready pod/storage-demo --timeout=120s
// Запишем в подключенное хранилище текстовый файл
// kubectl exec storage-demo -- sh -c "echo saved > /data/message.txt"
// Проверим содержимое
// kubectl exec storage-demo -- cat /data/message.txt

// =============================================================================
// ПРОБЫ
// =============================================================================
// - Startup probe - проверка, что приложение запущено или БД доступна
// - Readiness probe - готово-ли приложение принимать запросы?
// - Liveness probe - проверка работоспособности
//   Если несколько првоерок подряд неудачные - Kubernetes перезапускает контейнер

// Каждая копия приложения использует процессор и оперативную память
// Для этого есть параметры:
// - requests - запрос ресурсов
//   Если под другие Pods уже распределены ресурсы и нет места для нового запроса,
//   Kubernetes не сможет размечтить новый Pod
// - limits - сколько ресурсов разрешено использовать
//   При превышении лимита ограничивается процессорное время
//	 При превышении лимита памяти контейнер может быть остановлен

// Изменим deployment.yaml
// Добавим секции:
// - readinessProbe
// - livenessProbe
// - resources
// kubectl apply -f deployment.yaml
// kubectl rollout status deployment/go-web-service

// Изменим количество копий приложения
// kubectl scale deployment/go-web-service --replicas=3
// kubectl get pods -w

// =============================================================================
// GitHub Action
// =============================================================================
// В GitHub создаем новый public репозиторий с именем go-web-service
// Создаем и заполняем .gitignore
// Пушим проект в GitHub
// Создаем токен (Generate access token (classic)) на странице https://github.com/settings/tokens,
// где галочкой отмечаем "repo" и все дочерние элементы,
// у permissions выбираем "Repo Read $ Write"

// В DockerHub созадим токен https://app.docker.com/accounts/dockeredukozyr/settings/personal-access-tokens
// - Name = github-actions-go-service
// - Expiration date = None
// - Access permissions = Repo Public Read-only
// Копируем токен

// В GitHub переходим в настройки секретов репозитория
// https://github.com/dmitrykozyr/go-web-service/settings/secrets/actions
// Жмем "New repository secret" и добавляем две переменные:
// - DOCKERHUB_USERNAME: логин DockerHub
// - DOCKERHUB_TOKEN: созданный выше токен

// Создадим Workflow
// Создадаим папку .github/workflows и в ней файл docker-publish.yaml
// Заполняем его и пушим в GitHub
// Здесь должен запуститься workflow https://github.com/dmitrykozyr/go-web-service/actions/
// В DockerHub Должны появиться два образа: latest и еще один https://hub.docker.com/r/dockeredukozyr/go-web-service/tags

// Теперь образ опубликован, но Deployment еще используе прежнюю версию
// Смотрим ID успешного комита:
// git rev-parse HEAD
// kubectl set image deployment/go-web-service go-web-service=[логин DockerHub]/go-web-service:[номер коммита из предыдущей команды]
// После этого Deployment создаст новые Pods с указанным образом

// Проверим приложение
// kubectl port-forward service/go-web-service 8080:80
// В браузере http://localhost:8080/health
// Теперь это работает через CICD
// Проект в GitHub проверяется, собирается и образ публикуется в DockerHub,
// обновление по тегу компонента
