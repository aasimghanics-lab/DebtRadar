using System.Text.Json.Serialization;

namespace DebtRadar.AlertService;

/// <summary>
/// Mirrors the JSON shape returned by the Go backend's /api/debt-items
/// endpoint. Field names use the snake_case the Go API emits, mapped to
/// idiomatic C# properties via JsonPropertyName.
/// </summary>
public sealed class DebtItem
{
    [JsonPropertyName("id")]
    public string Id { get; set; } = "";

    [JsonPropertyName("title")]
    public string Title { get; set; } = "";

    [JsonPropertyName("description")]
    public string Description { get; set; } = "";

    [JsonPropertyName("component")]
    public string Component { get; set; } = "";

    [JsonPropertyName("severity")]
    public string Severity { get; set; } = "";

    [JsonPropertyName("status")]
    public string Status { get; set; } = "";

    [JsonPropertyName("est_hours")]
    public double EstHours { get; set; }

    [JsonPropertyName("created_at")]
    public DateTimeOffset CreatedAt { get; set; }
}

public sealed class Metrics
{
    [JsonPropertyName("total_open")]
    public int TotalOpen { get; set; }

    [JsonPropertyName("total_in_progress")]
    public int TotalInProgress { get; set; }

    [JsonPropertyName("total_resolved")]
    public int TotalResolved { get; set; }

    [JsonPropertyName("by_severity")]
    public Dictionary<string, int> BySeverity { get; set; } = new();

    [JsonPropertyName("est_hours_open")]
    public double EstHoursOpen { get; set; }
}
