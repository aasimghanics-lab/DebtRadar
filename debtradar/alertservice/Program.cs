namespace DebtRadar.AlertService;

/// <summary>
/// DebtRadar.AlertService — a small .NET worker that polls the Go
/// DebtRadar backend and raises alerts when technical debt crosses
/// configured thresholds (a critical item left open past SLA, too many
/// concurrent critical items, or remediation estimates trending up).
///
/// This models a common integration pattern at a company mid-modernization:
/// legacy .NET services and newer Go services coexisting, talking to each
/// other over REST rather than requiring a full rewrite. In production
/// this would run on a schedule (a Windows/Linux service, a Kubernetes
/// CronJob, or a Cloud Run job) instead of running once and exiting.
/// </summary>
public static class Program
{
    public static async Task<int> Main(string[] args)
    {
        if (args.Length > 0 && args[0] == "--test")
        {
            return Tests.Runner.RunAll();
        }

        var baseUrl = Environment.GetEnvironmentVariable("DEBTRADAR_API_BASE") ?? "http://localhost:8080";

        using var http = new HttpClient { BaseAddress = new Uri(baseUrl), Timeout = TimeSpan.FromSeconds(5) };
        var client = new DebtRadarClient(http);

        Console.WriteLine($"DebtRadar.AlertService — polling {baseUrl}");

        try
        {
            var items = await client.GetItemsAsync();
            var metrics = await client.GetMetricsAsync();

            var alerts = AlertEvaluator.Evaluate(items, metrics, DateTimeOffset.UtcNow);

            if (alerts.Count == 0)
            {
                Console.WriteLine("No alerts. All open technical debt is within thresholds.");
                return 0;
            }

            Console.WriteLine($"{alerts.Count} alert(s) raised:");
            foreach (var alert in alerts)
            {
                Console.WriteLine($"  [{alert.Severity.ToUpperInvariant()}] {alert.Message}");
            }
            return 1; // non-zero exit so a scheduler/CI job can flag "alerts present"
        }
        catch (HttpRequestException ex)
        {
            Console.Error.WriteLine($"Could not reach DebtRadar backend at {baseUrl}: {ex.Message}");
            Console.Error.WriteLine("Is the Go backend running? See ../backend/README or run `go run .` there first.");
            return 2;
        }
    }
}
