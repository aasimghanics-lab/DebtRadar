namespace DebtRadar.AlertService;

public sealed record Alert(string Severity, string Message);

/// <summary>
/// Pure business logic for deciding when open technical debt warrants an
/// alert. Kept free of any I/O (no HTTP, no console writes) specifically
/// so it can be unit tested in isolation from the network client.
/// </summary>
public static class AlertEvaluator
{
    private const int CriticalAgeHoursThreshold = 24;
    private const int CriticalCountThreshold = 2;

    public static List<Alert> Evaluate(IReadOnlyList<DebtItem> items, Metrics metrics, DateTimeOffset now)
    {
        var alerts = new List<Alert>();

        var openCritical = items
            .Where(i => i.Severity == "critical" && i.Status != "resolved")
            .ToList();

        foreach (var item in openCritical)
        {
            var ageHours = (now - item.CreatedAt).TotalHours;
            if (ageHours >= CriticalAgeHoursThreshold)
            {
                alerts.Add(new Alert(
                    "critical",
                    $"[{item.Component}] \"{item.Title}\" has been open {ageHours:F0}h " +
                    $"(id={item.Id}) — exceeds {CriticalAgeHoursThreshold}h SLA for critical debt."
                ));
            }
        }

        if (openCritical.Count >= CriticalCountThreshold)
        {
            alerts.Add(new Alert(
                "critical",
                $"{openCritical.Count} critical debt items are currently open — " +
                $"threshold is {CriticalCountThreshold}. Escalating to team lead."
            ));
        }

        if (metrics.EstHoursOpen > 0 && metrics.TotalOpen + metrics.TotalInProgress > 0)
        {
            var avgHours = metrics.EstHoursOpen / (metrics.TotalOpen + metrics.TotalInProgress);
            if (avgHours > 20)
            {
                alerts.Add(new Alert(
                    "warning",
                    $"Average estimated remediation size is {avgHours:F1}h per open item — " +
                    "consider breaking down large debt items into smaller tickets."
                ));
            }
        }

        return alerts;
    }
}
