#!/bin/bash

echo "=== ТЕСТ ВСЕХ ЭНДПОИНТОВ ==="

# 1. Регистрация первого пользователя
echo -e "\n1. Регистрируем пользователя ivan..."
TOKEN_IVAN=$(curl -s -X POST http://localhost:8080/api/auth \
  -H "Content-Type: application/json" \
  -d '{"username":"ivan","password":"123"}' | \
  grep -o '"token":"[^"]*"' | cut -d'"' -f4)

echo "Токен ivan: ${TOKEN_IVAN:0:30}..."

# 2. Регистрация второго пользователя
echo -e "\n2. Регистрируем пользователя maria..."
TOKEN_MARIA=$(curl -s -X POST http://localhost:8080/api/auth \
  -H "Content-Type: application/json" \
  -d '{"username":"maria","password":"456"}' | \
  grep -o '"token":"[^"]*"' | cut -d'"' -f4)

echo "Токен maria: ${TOKEN_MARIA:0:30}..."

# 3. Получаем инфо ivan
echo -e "\n3. Информация об ivan:"
curl -s http://localhost:8080/api/info \
  -H "Authorization: Bearer $TOKEN_IVAN" | jq .

# 4. Добавляем монеты ivan
echo -e "\n4. Добавляем 100 монет ivan:"
curl -s -X POST http://localhost:8080/api/add-coins \
  -H "Authorization: Bearer $TOKEN_IVAN" \
  -H "Content-Type: application/json" \
  -d '{"amount": 100}' | jq .

# 5. Отправляем монеты от ivan к maria
echo -e "\n5. Отправляем 30 монет от ivan к maria:"
curl -s -X POST http://localhost:8080/api/send-coin \
  -H "Authorization: Bearer $TOKEN_IVAN" \
  -H "Content-Type: application/json" \
  -d '{"to_username": "maria", "amount": 30}' | jq .

# 6. Снимаем монеты у ivan
echo -e "\n6. Снимаем 20 монет у ivan:"
curl -s -X POST http://localhost:8080/api/subtract-coins \
  -H "Authorization: Bearer $TOKEN_IVAN" \
  -H "Content-Type: application/json" \
  -d '{"amount": 20}' | jq .

# 7. Финальные балансы
echo -e "\n7. Финальный баланс ivan:"
curl -s http://localhost:8080/api/info \
  -H "Authorization: Bearer $TOKEN_IVAN" | jq .

echo -e "\n8. Финальный баланс maria:"
curl -s http://localhost:8080/api/info \
  -H "Authorization: Bearer $TOKEN_MARIA" | jq .

echo -e "\n=== ТЕСТ ЗАВЕРШЕН ==="