namespace go.github.com.go_chi.chi.v5;

using expvar = expvar_package;
using http = go.net.http_package;
using pprof = go.net.http.pprof_package;
using chi = go.github.com.go_chi.chi.v5.chi_package;
using go.github.com.go_chi.chi.v5;
using go.net;
using go.net.http;

partial class middleware_package {

public static http.Handler Profiler() {
    var r = chi.NewRouter();
    r.Use(NoCache);

    r.Get("/", [GoFunc("Profiler.func1")] (http.ResponseWriter w, ж<http.Request> rΔ1) => {
        http.Redirect(w, rΔ1, rΔ1.RequestURI + "/pprof/"u8, http.StatusMovedPermanently);
    });
    r.HandleFunc("/pprof", [GoFunc("Profiler.func2")] (http.ResponseWriter w, ж<http.Request> rΔ2) => {
        http.Redirect(w, rΔ2, rΔ2.RequestURI + "/"u8, http.StatusMovedPermanently);
    });

    r.HandleFunc("/pprof/*", new http.HandlerFunc(pprof.Index));
    r.HandleFunc("/pprof/cmdline", new http.HandlerFunc(pprof.Cmdline));
    r.HandleFunc("/pprof/profile", new http.HandlerFunc(pprof.Profile));
    r.HandleFunc("/pprof/symbol", new http.HandlerFunc(pprof.Symbol));
    r.HandleFunc("/pprof/trace", new http.HandlerFunc(pprof.Trace));
    r.Handle("/vars", expvar.Handler());

    r.Handle("/pprof/goroutine", pprof.Handler("goroutine"));
    r.Handle("/pprof/threadcreate", pprof.Handler("threadcreate"));
    r.Handle("/pprof/mutex", pprof.Handler("mutex"));
    r.Handle("/pprof/heap", pprof.Handler("heap"));
    r.Handle("/pprof/block", pprof.Handler("block"));
    r.Handle("/pprof/allocs", pprof.Handler("allocs"));

    return new chi.MuxжHandler(r);
}

} // end middleware_package
