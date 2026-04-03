.PHONY:
.SILENT:

# имя бинарника
TARGET = .bin/cmd.exe
#Исходник
SOURCE = cmd/main.go

build: #сборка бинарника
	go build -o ${TARGET} ${SOURCE}

run: build #локальный запуск
	${TARGET}

swag: #генерация документации
	swag init -g cmd/main.go --output docs --parseDependency --parseInternal