namespace DebtRadar.AlertService.Tests;

/// <summary>
/// A minimal, dependency-free test harness for AlertEvaluator. This
/// project intentionally avoids xUnit/NUnit/MSTest packages so it builds
/// with nothing beyond the base .NET SDK — no NuGet restore required.
/// Each Test* method returns true/false; Runner.Main reports PASS/FAIL
/// for each and exits non-zero if anything failed, so it still works
/// as a real CI gate.
/// </summary>
public static class AlertEvaluatorTests
{
    private static DebtItem MakeItem(string severity, string status, DateTimeOffset createdAt, string id = "1") =>
        new()
        {
            Id = id,
            Title = "Test item",
            Component = "test-component",
            Severity = severity,
            Status = status,
            EstHours = 10,
            CreatedAt = createdAt,
        };

    public static bool NoAlerts_WhenNoCriticalItems()
    {
        var now = DateTimeOffset.UtcNow;
        var items = new List<DebtItem>
        {
            MakeItem("low", "open", now.AddHours(-48)),
            MakeItem("medium", "open", now.AddHours(-48)),
        };
        var metrics = new Metrics { TotalOpen = 2, EstHoursOpen = 20 };

        var alerts = AlertEvaluator.Evaluate(items, metrics, now);
        return alerts.Count == 0;
    }

    public static bool Alerts_WhenCriticalItemExceedsAgeSla()
    {
        var now = DateTimeOffset.UtcNow;
        var items = new List<DebtItem>
        {
            MakeItem("critical", "open", now.AddHours(-30)),
        };
        var metrics = new Metrics { TotalOpen = 1, EstHoursOpen = 10 };

        var alerts = AlertEvaluator.Evaluate(items, metrics, now);
        return alerts.Any(a => a.Severity == "critical" && a.Message.Contains("SLA"));
    }

    public static bool NoAlert_WhenCriticalItemUnderAgeSla()
    {
        var now = DateTimeOffset.UtcNow;
        var items = new List<DebtItem>
        {
            MakeItem("critical", "open", now.AddHours(-2)),
        };
        var metrics = new Metrics { TotalOpen = 1, EstHoursOpen = 10 };

        var alerts = AlertEvaluator.Evaluate(items, metrics, now);
        return alerts.Count == 0;
    }

    public static bool Alerts_WhenCriticalCountThresholdReached()
    {
        var now = DateTimeOffset.UtcNow;
        var items = new List<DebtItem>
        {
            MakeItem("critical", "open", now.AddHours(-1), "1"),
            MakeItem("critical", "in_progress", now.AddHours(-1), "2"),
        };
        var metrics = new Metrics { TotalOpen = 1, TotalInProgress = 1, EstHoursOpen = 20 };

        var alerts = AlertEvaluator.Evaluate(items, metrics, now);
        return alerts.Any(a => a.Message.Contains("2 critical debt items"));
    }

    public static bool ResolvedCriticalItems_DoNotTriggerAlerts()
    {
        var now = DateTimeOffset.UtcNow;
        var items = new List<DebtItem>
        {
            MakeItem("critical", "resolved", now.AddHours(-100)),
        };
        var metrics = new Metrics { TotalResolved = 1 };

        var alerts = AlertEvaluator.Evaluate(items, metrics, now);
        return alerts.Count == 0;
    }

    public static bool Alerts_WhenAverageRemediationSizeIsLarge()
    {
        var now = DateTimeOffset.UtcNow;
        var items = new List<DebtItem>();
        var metrics = new Metrics { TotalOpen = 1, TotalInProgress = 0, EstHoursOpen = 40 }; // avg 40h/item

        var alerts = AlertEvaluator.Evaluate(items, metrics, now);
        return alerts.Any(a => a.Severity == "warning" && a.Message.Contains("remediation size"));
    }
}

public static class Runner
{
    public static int RunAll()
    {
        var tests = new (string Name, Func<bool> Fn)[]
        {
            ("NoAlerts_WhenNoCriticalItems", AlertEvaluatorTests.NoAlerts_WhenNoCriticalItems),
            ("Alerts_WhenCriticalItemExceedsAgeSla", AlertEvaluatorTests.Alerts_WhenCriticalItemExceedsAgeSla),
            ("NoAlert_WhenCriticalItemUnderAgeSla", AlertEvaluatorTests.NoAlert_WhenCriticalItemUnderAgeSla),
            ("Alerts_WhenCriticalCountThresholdReached", AlertEvaluatorTests.Alerts_WhenCriticalCountThresholdReached),
            ("ResolvedCriticalItems_DoNotTriggerAlerts", AlertEvaluatorTests.ResolvedCriticalItems_DoNotTriggerAlerts),
            ("Alerts_WhenAverageRemediationSizeIsLarge", AlertEvaluatorTests.Alerts_WhenAverageRemediationSizeIsLarge),
        };

        int failed = 0;
        foreach (var (name, fn) in tests)
        {
            bool passed;
            try { passed = fn(); }
            catch (Exception ex) { passed = false; Console.WriteLine($"  exception: {ex.Message}"); }

            Console.WriteLine($"[{(passed ? "PASS" : "FAIL")}] {name}");
            if (!passed) failed++;
        }

        Console.WriteLine($"\n{tests.Length - failed}/{tests.Length} tests passed.");
        return failed == 0 ? 0 : 1;
    }
}
