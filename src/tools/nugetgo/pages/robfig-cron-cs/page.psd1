# The hand-written parts of the pages of robfig-cron-cs (NugetgoPages.psm1 says what each is).
@{
    What    = 'a Go package that runs jobs by a cron schedule'
    Source  = 'https://github.com/robfig/cron'
    AboutHead = 'About robfig/cron'
    About   = '[robfig/cron](https://github.com/robfig/cron) reads schedules in the form of cron, such as `30 9 * * MON-FRI` or `@every 5m`, says when the next time is, and runs functions at those times.'
    NewCode = 'New C# code has Cronos or Quartz.NET.'
    Limits  = @(
        'One test, `TestChainSkipIfStillRunning/runs_immediately`, gives a job 2 ms to start and end. In C# the first run of a job can take longer, because .NET compiles it then. The job runs.'
    )
    Tested  = @(
        'The test with the limit of 2 ms passes in some runs and fails in others. Where it failed it is counted as disclosed, with the test that holds it.'
    )
    Thanks  = 'The library is the work of Rob Figueiredo and the contributors: [github.com/robfig/cron](https://github.com/robfig/cron). Thank you.'
}
