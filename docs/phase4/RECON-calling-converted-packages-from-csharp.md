# RECON: calling converted packages from hand-written C#

A point-in-time record, 2026-12-27. Source: the demo of client-go-cs, a short hand-written C# program over the
converted `k8s.io/client-go` (go2cs 1.26.12.1, linux/amd64). Its output equals the same program's in Go. The "rather"
column is a wish, not a design; none of it has been tried.

## 1. Methods are extension methods

Had to write, one `using` for each parent namespace, or the compiler says the clientset has no `CoreV1` (CS1061):

```csharp
using go.k8s.io.apimachinery.pkg;
using go.k8s.io.apimachinery.pkg.api;
using go.k8s.io.apimachinery.pkg.runtime.serializer;
using go.k8s.io.client_go.kubernetes;
using go.k8s.io.client_go.kubernetes.typed.core;
```

Rather: naming a package, as the alias lines already do (`using fake = ...fake_package;`), brings its methods.

## 2. Pointers

```csharp
var back = Ꮡ(new corev1.Pod());                        // a *Pod
Console.Write(back.Value.Name);                        // read through it
var ev = ᐸꟷ(watcher.ResultChan());
var p = ev.Object._<ж<corev1.Pod>>();                  // type assertion to *Pod
```

Rather: ASCII names for the pointer type, address-of and channel receive, beside the Go-like ones.

## 3. Interfaces are not implicit

```csharp
static T As<T>(object value) => value._<T>();

var codec = json.NewSerializerWithOptions(As<json.MetaFactory>(json.DefaultMetaFactory),
    As<runtime.ObjectCreater>(scheme.Scheme), As<runtime.ObjectTyper>(scheme.Scheme), new json.SerializerOptions());
codec.Encode(As<runtime.Object>(original), As<io.Writer>(text));
```

Rather: `codec.Encode(original, text)`. The converter does this by writing `[assembly: GoImplement<...>]` records and
calling generated adapters (`new v1_PodжObject(original)`); a hand-written caller has neither.

## 4. Go's own types

```csharp
var names = new List<string>();
foreach (var (_, p) in range(list.Value.Items))        // index and element
    names.Add(p.Name.ToString());                      // @string to string
var (created, createError) = pods.Create(ctx, p, new metav1.CreateOptions());
if (createError != default!) { /* Go's nil */ }
var cpu = back.Value.Spec.Containers[0].Resources.Requests[corev1.ResourceCPU];
Console.Write(Ꮡ(cpu).String());                        // a pointer-receiver method on a map value
```

Rather: `foreach (var p in list.Items)`, `error` comparable to `null`, `cpu.ToString()`.

## What needed nothing

Constructing the API objects reads well (`new corev1.PodSpec(Containers: ...)` with named arguments), and no package
initialization call was needed: the client-go scheme was registered when the program used it.
