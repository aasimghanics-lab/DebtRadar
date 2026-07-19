using System.Net.Http.Json;

namespace DebtRadar.AlertService;

/// <summary>
/// Thin typed client over the DebtRadar Go backend's REST API. Kept
/// dependency-free (System.Net.Http.Json only, no external packages) so
/// this project builds and runs with nothing beyond the base .NET SDK.
/// </summary>
public sealed class DebtRadarClient
{
    private readonly HttpClient _http;

    public DebtRadarClient(HttpClient http)
    {
        _http = http;
    }

    public async Task<List<DebtItem>> GetItemsAsync(string? severity = null, string? status = null, CancellationToken ct = default)
    {
        var query = new List<string>();
        if (!string.IsNullOrEmpty(severity)) query.Add($"severity={severity}");
        if (!string.IsNullOrEmpty(status)) query.Add($"status={status}");
        var qs = query.Count > 0 ? "?" + string.Join("&", query) : "";

        var items = await _http.GetFromJsonAsync<List<DebtItem>>($"/api/debt-items{qs}", ct);
        return items ?? new List<DebtItem>();
    }

    public async Task<Metrics> GetMetricsAsync(CancellationToken ct = default)
    {
        var metrics = await _http.GetFromJsonAsync<Metrics>("/api/metrics", ct);
        return metrics ?? new Metrics();
    }
}
