package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // 运行镜像不带时区库, 编进二进制

	"random-api-go/config"
	"random-api-go/database"
	"random-api-go/handler"
	"random-api-go/middleware"
	"random-api-go/router"
	"random-api-go/service"

	"github.com/woodchen-ink/go-web-utils/rrstatic"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	if err := config.Load(); err != nil {
		return err
	}
	cfg := config.Get()
	if err := database.Initialize(cfg.DataDir); err != nil {
		return err
	}
	defer database.Close()

	svc, err := service.New(cfg)
	if err != nil {
		return err
	}
	h := handler.New(svc)

	var web http.Handler
	if st, err := os.Stat(cfg.WebDir); err == nil && st.IsDir() {
		web, err = rrstatic.New(rrstatic.Config{
			Root:          cfg.WebDir,
			DynamicRoutes: []string{"/admin/*"},
			SEOInject:     h.SEOInject,
		})
		if err != nil {
			return err
		}
	} else {
		log.Printf("前端产物目录 %s 不存在, 只提供接口与随机端点", cfg.WebDir)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 预加载在后台进行, 服务立即开始监听; 未缓存的数据源在首次请求时由其它就绪数据源兜底
	go service.RunPreloader(ctx, svc.Cache)

	limiter := middleware.NewRateLimiter(cfg.TrustedProxyHeader, cfg.TrustedProxyCIDRs)
	server := &http.Server{
		Addr:              cfg.Port,
		Handler:           router.New(h, web, limiter),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	errCh := make(chan error, 1)
	go func() {
		log.Printf("服务启动: %s", cfg.Port)
		errCh <- server.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
	}
	log.Println("服务关闭中...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	err = server.Shutdown(shutdownCtx)
	svc.Shutdown()
	return err
}
