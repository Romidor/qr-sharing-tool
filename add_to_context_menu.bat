@echo off
title Добавление пункта "Поделиться через QR код" в контекстное меню

:: Запрос прав администратора
net session >nul 2>&1
if %errorlevel% neq 0 (
    echo Запуск от имени администратора...
    powershell start -verb runas '%0'
    exit /b
)

:: ------------------------------------------------------------
:: ПУТЬ ФОРМИРУЕТСЯ АВТОМАТИЧЕСКИ: папка скрипта + bin\share-file.exe
:: ------------------------------------------------------------
set "SCRIPT_DIR=%~dp0"
set "PROGRAM_PATH=%SCRIPT_DIR%bin\share-file.exe"

:: Если программа не существует, предупредить, но продолжить
if not exist "%PROGRAM_PATH%" (
    echo ВНИМАНИЕ: программа не найдена по пути "%PROGRAM_PATH%"
    echo Убедитесь, что рядом с этим скриптом есть папка bin, а в ней - файл share-file.exe
    echo.
    choice /C YN /M "Продолжить добавление пункта меню с этим путём"
    if errorlevel 2 exit /b
)

:: Ключ в реестре: HKEY_CLASSES_ROOT\*\shell\ShareViaQR
set "KEY_ROOT=HKCR\*\shell\ShareViaQR"
set "KEY_CMD=HKCR\*\shell\ShareViaQR\command"

:: Удаляем предыдущую версию (если есть)
reg delete "%KEY_ROOT%" /f >nul 2>&1

:: Создаём основной раздел
reg add "%KEY_ROOT%" /f >nul

:: Задаём отображаемое имя пункта меню (MUIVerb)
reg add "%KEY_ROOT%" /v MUIVerb /t REG_SZ /d "Поделиться через QR код" /f

:: (Опционально) Иконка - раскомментируйте, если нужно
:: reg add "%KEY_ROOT%" /v Icon /t REG_SZ /d "%PROGRAM_PATH%" /f

:: Создаём подраздел command и прописываем команду
reg add "%KEY_CMD%" /f >nul
reg add "%KEY_CMD%" /ve /t REG_SZ /d "\"%PROGRAM_PATH%\" \"%%1\"" /f

echo.
echo Готово! Пункт "Поделиться через QR код" добавлен в контекстное меню файлов.
echo Исполняемый файл: %PROGRAM_PATH%
echo Чтобы удалить пункт меню, выполните от администратора:
echo   reg delete "HKCR\*\shell\ShareViaQR" /f
pause