# --- Build stage ---
FROM mcr.microsoft.com/dotnet/sdk:8.0 AS build
WORKDIR /src
COPY . .
RUN dotnet publish -c Release -o /out

# --- Runtime stage ---
FROM mcr.microsoft.com/dotnet/runtime:8.0
WORKDIR /app
COPY --from=build /out .
ENV DEBTRADAR_API_BASE=http://backend:8080
ENTRYPOINT ["dotnet", "DebtRadar.AlertService.dll"]
