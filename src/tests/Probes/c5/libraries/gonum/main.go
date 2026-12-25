package main

import (
	"fmt"
	"math"
	"math/rand/v2"

	"gonum.org/v1/gonum/floats"
	"gonum.org/v1/gonum/graph/path"
	"gonum.org/v1/gonum/graph/simple"
	"gonum.org/v1/gonum/integrate"
	"gonum.org/v1/gonum/mat"
	"gonum.org/v1/gonum/optimize"
	"gonum.org/v1/gonum/stat"
	"gonum.org/v1/gonum/stat/distuv"
)

func main() {
	a := mat.NewDense(3, 3, []float64{4, 1, 2, 1, 3, 0, 2, 0, 5})
	b := mat.NewVecDense(3, []float64{1, 2, 3})
	var x mat.VecDense
	fmt.Println(x.SolveVec(a, b), mat.Formatted(&x))
	var inv, prod mat.Dense
	fmt.Println(inv.Inverse(a), mat.Det(a), mat.Trace(a), mat.Cond(a, 2), mat.Norm(a, 2))
	prod.Mul(a, &inv)
	fmt.Println(mat.EqualApprox(&prod, mat.NewDiagDense(3, []float64{1, 1, 1}), 1e-12))
	fmt.Printf("%.4f\n%v\n", mat.Formatted(&inv, mat.Prefix(" "), mat.Squeeze()), inv.RawMatrix().Data)
	var eig mat.EigenSym
	fmt.Println(eig.Factorize(mat.NewSymDense(3, []float64{4, 1, 2, 1, 3, 0, 2, 0, 5}), true), eig.Values(nil))
	var svd mat.SVD
	fmt.Println(svd.Factorize(mat.NewDense(2, 3, []float64{1, 2, 3, 4, 5, 6}), mat.SVDThin), svd.Values(nil))
	var qr mat.QR
	qr.Factorize(a)
	var r mat.Dense
	qr.RTo(&r)
	fmt.Println(r.RawMatrix().Data)
	var e mat.Eigen
	e.Factorize(mat.NewDense(2, 2, []float64{0, -1, 1, 0}), mat.EigenRight)
	fmt.Println(e.Values(nil))
	func() {
		defer func() { fmt.Println("recovered:", recover()) }()
		var d mat.Dense
		d.Mul(a, mat.NewDense(2, 2, nil))
	}()
	var z mat.VecDense
	fmt.Println(z.SolveVec(mat.NewDense(2, 2, []float64{1, 2, 2, 4}), mat.NewVecDense(2, []float64{1, 1})))
	xs := []float64{32.32, 56.98, 21.52, 44.32, 55.63, 13.75, 43.47, 43.34, 12.34}
	mean, std := stat.MeanStdDev(xs, nil)
	s := append([]float64(nil), xs...)
	floats.Argsort(s, make([]int, len(s)))
	fmt.Println(mean, std, stat.Quantile(0.5, stat.Empirical, s, nil), stat.Skew(xs, nil), stat.ExKurtosis(xs, nil), floats.Sum(xs), floats.Norm(xs, 2), floats.MaxIdx(xs))
	al, be := stat.LinearRegression(xs[:8], xs[1:], nil, false)
	fmt.Println(al, be, stat.Correlation(xs[:8], xs[1:], nil))
	src := rand.NewPCG(1, 2)
	n := distuv.Normal{Mu: 1, Sigma: 2, Src: src}
	fmt.Println(n.Rand(), n.Rand(), n.CDF(0.5), n.Quantile(0.975), n.Prob(1))
	g := distuv.Gamma{Alpha: 2.5, Beta: 1, Src: src}
	p := distuv.Poisson{Lambda: 50, Src: src}
	fmt.Println(g.Rand(), g.CDF(2), p.Rand(), p.CDF(45), distuv.StudentsT{Nu: 5, Sigma: 1}.CDF(1.5), distuv.Beta{Alpha: 2, Beta: 3}.Quantile(0.3), distuv.ChiSquared{K: 3}.Survival(7.8))
	res, err := optimize.Minimize(optimize.Problem{Func: func(x []float64) float64 { return math.Pow(1-x[0], 2) + 100*math.Pow(x[1]-x[0]*x[0], 2) }, Grad: func(g, x []float64) {
		g[0], g[1] = -2*(1-x[0])-400*x[0]*(x[1]-x[0]*x[0]), 200*(x[1]-x[0]*x[0])
	}}, []float64{-1.2, 1}, nil, &optimize.BFGS{})
	fmt.Println(res.X, res.F, res.Status, res.MajorIterations, err)
	res, err = optimize.Minimize(optimize.Problem{Func: func(x []float64) float64 { return math.Abs(x[0]-3) + x[1]*x[1] }}, []float64{0, 1}, nil, &optimize.NelderMead{})
	fmt.Println(res.X, res.F, res.Status, err)
	var px, py []float64
	for i := range 11 {
		px, py = append(px, float64(i)/10), append(py, math.Sin(float64(i)/10))
	}
	fmt.Println(integrate.Trapezoidal(px, py), integrate.Simpsons(px, py))
	wg := simple.NewWeightedDirectedGraph(0, math.Inf(1))
	for _, e := range [][3]float64{{1, 2, 7}, {1, 3, 9}, {1, 6, 14}, {2, 3, 10}, {2, 4, 15}, {3, 4, 11}, {3, 6, 2}, {4, 5, 6}, {6, 5, 9}} {
		wg.SetWeightedEdge(simple.WeightedEdge{F: simple.Node(int64(e[0])), T: simple.Node(int64(e[1])), W: e[2]})
	}
	nodes, w := path.DijkstraFrom(simple.Node(1), wg).To(5)
	fmt.Println(nodes, w)
}
