// Package main 提供 task 服务的并发压测工具，重点验证写操作的数据一致性。
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

const baseURL = "http://127.0.0.1:8003"

type apiResp struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

type stats struct {
	total   int64
	success int64
	failed  int64
	codes   sync.Map // code -> count
	latency []int64
}

func (s *stats) record(code int, latencyMs int64) {
	atomic.AddInt64(&s.total, 1)
	if code == 0 {
		atomic.AddInt64(&s.success, 1)
	} else {
		atomic.AddInt64(&s.failed, 1)
	}
	v, _ := s.codes.LoadOrStore(code, new(int64))
	atomic.AddInt64(v.(*int64), 1)
	s.latency = append(s.latency, latencyMs)
}

func (s *stats) report(name string, elapsed time.Duration) {
	fmt.Printf("\n=== %s 结果 ===\n", name)
	fmt.Printf("总请求: %d  成功: %d  失败: %d  耗时: %v\n", s.total, s.success, s.failed, elapsed)
	if elapsed > 0 {
		fmt.Printf("吞吐: %.1f req/s\n", float64(s.total)/elapsed.Seconds())
	}
	codes := make(map[int]int64)
	s.codes.Range(func(k, v any) bool { codes[k.(int)] = atomic.LoadInt64(v.(*int64)); return true })
	fmt.Printf("响应码分布: %v\n", codes)
	if len(s.latency) > 0 {
		sorted := make([]int64, len(s.latency))
		copy(sorted, s.latency)
		// 简单插入排序取分位数（压测样本量小，足够）
		for i := 1; i < len(sorted); i++ {
			for j := i; j > 0 && sorted[j] < sorted[j-1]; j-- {
				sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
			}
		}
		fmt.Printf("延迟 P50=%dms P95=%dms P99=%dms Max=%dms\n",
			sorted[len(sorted)/2], sorted[len(sorted)*95/100], sorted[len(sorted)*99/100], sorted[len(sorted)-1])
	}
}

func post(path, token string, body any) (apiResp, int64, error) {
	payload, _ := json.Marshal(body)
	return doReq("POST", path, token, payload)
}

func put(path, token string, body any) (apiResp, int64, error) {
	payload, _ := json.Marshal(body)
	return doReq("PUT", path, token, payload)
}

func get(path, token string) (apiResp, int64, error) {
	return doReq("GET", path, token, nil)
}

func doReq(method, path, token string, payload []byte) (apiResp, int64, error) {
	req, err := http.NewRequest(method, baseURL+path, bytes.NewReader(payload))
	if err != nil {
		return apiResp{}, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	start := time.Now()
	resp, err := http.DefaultClient.Do(req)
	latency := time.Since(start).Milliseconds()
	if err != nil {
		return apiResp{}, latency, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return apiResp{}, latency, err
	}
	var out apiResp
	if err = json.Unmarshal(data, &out); err != nil {
		return apiResp{Code: -1, Message: string(data)}, latency, err
	}
	return out, latency, nil
}

func mustLogin(deviceId string) (string, error) {
	resp, _, err := post("/v1/task/users/login", "", map[string]any{
		"loginType": "guest", "deviceId": deviceId,
	})
	if err != nil {
		return "", err
	}
	if resp.Code != 0 {
		return "", fmt.Errorf("login failed: code=%d msg=%s", resp.Code, resp.Message)
	}
	var d struct {
		AccessToken string `json:"accessToken"`
	}
	json.Unmarshal(resp.Data, &d)
	return d.AccessToken, nil
}

func mustCreateCircle(token, name string) (uint64, error) {
	resp, _, err := post("/v1/circles", token, map[string]any{"name": name})
	if err != nil {
		return 0, err
	}
	if resp.Code != 0 {
		return 0, fmt.Errorf("create circle failed: code=%d msg=%s", resp.Code, resp.Message)
	}
	var d struct {
		CircleId uint64 `json:"circleId"`
	}
	json.Unmarshal(resp.Data, &d)
	return d.CircleId, nil
}

func mustAddMember(token string, circleId uint64, name string) (uint64, error) {
	path := fmt.Sprintf("/v1/circles/%d/members", circleId)
	resp, _, err := post(path, token, map[string]any{"displayName": name, "role": "member"})
	if err != nil {
		return 0, err
	}
	if resp.Code != 0 {
		return 0, fmt.Errorf("add member failed: code=%d msg=%s", resp.Code, resp.Message)
	}
	var d struct {
		MemberId uint64 `json:"memberId"`
	}
	json.Unmarshal(resp.Data, &d)
	return d.MemberId, nil
}

// 场景1：并发同设备登录，验证不会创建重复账号。
func scenarioConcurrentLogin(n int) {
	var wg sync.WaitGroup
	var s stats
	deviceId := fmt.Sprintf("loadtest-login-%d", time.Now().UnixNano())
	start := time.Now()
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp, lat, err := post("/v1/task/users/login", "", map[string]any{
				"loginType": "guest", "deviceId": deviceId,
			})
			if err != nil {
				s.record(-1, lat)
				return
			}
			s.record(resp.Code, lat)
		}()
	}
	wg.Wait()
	s.report("并发同设备登录", time.Since(start))
}

// 场景2：并发完成同一个 occurrence，验证不会重复加星。
func scenarioConcurrentComplete(n int) {
	token, err := mustLogin(fmt.Sprintf("loadtest-complete-%d", time.Now().UnixNano()))
	if err != nil {
		fmt.Println("准备失败:", err)
		return
	}
	cid, err := mustCreateCircle(token, "压测-完成任务")
	if err != nil {
		fmt.Println("准备失败:", err)
		return
	}
	mid, err := mustAddMember(token, cid, "压测成员")
	if err != nil {
		fmt.Println("准备失败:", err)
		return
	}
	today := time.Now().UTC().Format("2006-01-02")
	resp, _, err := post("/v1/tasks", token, map[string]any{
		"circleId": cid, "title": "并发完成测试", "rewardStars": 10,
		"memberIds": []uint64{mid}, "repeatRule": "none", "startDate": today,
	})
	if err != nil || resp.Code != 0 {
		fmt.Println("创建任务失败:", err, resp.Message)
		return
	}
	list, _, _ := get(fmt.Sprintf("/v1/tasks?circleId=%d", cid), token)
	var ld struct {
		List []struct {
			OccurrenceId uint64 `json:"occurrenceId"`
		} `json:"list"`
	}
	json.Unmarshal(list.Data, &ld)
	if len(ld.List) == 0 {
		fmt.Println("没有任务实例")
		return
	}
	oid := ld.List[0].OccurrenceId
	fmt.Printf("准备完成: circle=%d member=%d occurrence=%d\n", cid, mid, oid)

	var wg sync.WaitGroup
	var s stats
	start := time.Now()
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			path := fmt.Sprintf("/v1/tasks/%d/complete", oid)
			r, lat, err := post(path, token, map[string]any{})
			if err != nil {
				s.record(-1, lat)
				return
			}
			s.record(r.Code, lat)
		}()
	}
	wg.Wait()
	s.report("并发完成同一任务", time.Since(start))
	fmt.Printf("预期: 只有1个成功(code=0)，其余为'非待完成'(code=51)；星星应只加10\n")
}

// 场景3：并发兑换奖励，验证不会超扣。
var redeemFailSample sync.Map

func scenarioConcurrentRedeem(n int) {
	token, err := mustLogin(fmt.Sprintf("loadtest-redeem-%d", time.Now().UnixNano()))
	if err != nil {
		fmt.Println("准备失败:", err)
		return
	}
	cid, err := mustCreateCircle(token, "压测-兑换奖励")
	if err != nil {
		fmt.Println("准备失败:", err)
		return
	}
	mid, err := mustAddMember(token, cid, "压测成员")
	if err != nil {
		fmt.Println("准备失败:", err)
		return
	}
	// 给成员 100 星
	post("/v1/stars/adjust", token, map[string]any{"memberId": mid, "direction": "plus", "amount": 100, "reason": "压测充值"})
	// 创建奖励 20 星，可重复
	rresp, _, _ := post("/v1/rewards", token, map[string]any{
		"circleId": cid, "name": "压测奖励", "costStars": 20,
		"repeatRule": "day", "memberIds": []uint64{mid},
	})
	var rd struct {
		RewardId uint64 `json:"rewardId"`
	}
	json.Unmarshal(rresp.Data, &rd)
	fmt.Printf("准备完成: circle=%d member=%d reward=%d 余额=100 每次扣20 → 最多成功5次\n", cid, mid, rd.RewardId)

	var wg sync.WaitGroup
	var s stats
	start := time.Now()
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			path := fmt.Sprintf("/v1/rewards/%d/redeem", rd.RewardId)
			r, lat, err := post(path, token, map[string]any{"memberId": mid})
			if err != nil {
				s.record(-1, lat)
				return
			}
			s.record(r.Code, lat)
			if r.Code != 0 {
				redeemFailSample.LoadOrStore(fmt.Sprintf("code=%d msg=%s", r.Code, r.Message), true)
			}
		}()
	}
	wg.Wait()
	s.report("并发兑换奖励", time.Since(start))
	redeemFailSample.Range(func(k, v any) bool { fmt.Printf("失败样本: %v\n", k); return true })

	bal, _, _ := get(fmt.Sprintf("/v1/stars/balance?memberId=%d", mid), token)
	fmt.Printf("最终余额: %s\n", string(bal.Data))
	fmt.Println("预期: 最多5次成功，余额>=0，流水总额与余额变动一致")
}

// 场景4：多用户混合负载，每个用户独立操作，验证吞吐与跨用户数据隔离。
func scenarioMixedUsers(n int) {
	var wg sync.WaitGroup
	var s stats
	start := time.Now()
	stamp := time.Now().UnixNano()

	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			// 每个用户独立设备登录
			token, err := mustLogin(fmt.Sprintf("loadtest-mixed-%d-%d", stamp, idx))
			if err != nil {
				s.record(-1, 0)
				return
			}
			cid, err := mustCreateCircle(token, fmt.Sprintf("混合负载-%d", idx))
			if err != nil {
				s.record(-1, 0)
				return
			}
			mid, err := mustAddMember(token, cid, fmt.Sprintf("成员%d", idx))
			if err != nil {
				s.record(-1, 0)
				return
			}
			// 加星
			r, lat, err := post("/v1/stars/adjust", token, map[string]any{
				"memberId": mid, "direction": "plus", "amount": 10, "reason": "混合负载",
			})
			if err != nil {
				s.record(-1, lat)
				return
			}
			s.record(r.Code, lat)
			// 创建并完成任务
			today := time.Now().UTC().Format("2006-01-02")
			r, lat, err = post("/v1/tasks", token, map[string]any{
				"circleId": cid, "title": "混合任务", "rewardStars": 5,
				"memberIds": []uint64{mid}, "repeatRule": "none", "startDate": today,
			})
			if err != nil {
				s.record(-1, lat)
				return
			}
			s.record(r.Code, lat)
			list, lat, _ := get(fmt.Sprintf("/v1/tasks?circleId=%d", cid), token)
			var ld struct {
				List []struct {
					OccurrenceId uint64 `json:"occurrenceId"`
				} `json:"list"`
			}
			json.Unmarshal(list.Data, &ld)
			if len(ld.List) > 0 {
				r, lat, err = post(fmt.Sprintf("/v1/tasks/%d/complete", ld.List[0].OccurrenceId), token, map[string]any{})
				if err != nil {
					s.record(-1, lat)
					return
				}
				s.record(r.Code, lat)
			}
		}(i)
	}
	wg.Wait()
	s.report("多用户混合负载", time.Since(start))
	fmt.Println("预期: 全部 code=0；每个成员余额应为 15（加星10+任务5），跨用户互不干扰")
}

func main() {
	concurrency := flag.Int("n", 20, "并发数")
	scenario := flag.String("s", "all", "场景: login|complete|redeem|mixed|all")
	flag.Parse()

	fmt.Printf("Task 服务并发压测 并发数=%d 场景=%s\n", *concurrency, *scenario)
	if *scenario == "all" || *scenario == "login" {
		scenarioConcurrentLogin(*concurrency)
	}
	if *scenario == "all" || *scenario == "complete" {
		scenarioConcurrentComplete(*concurrency)
	}
	if *scenario == "all" || *scenario == "redeem" {
		scenarioConcurrentRedeem(*concurrency)
	}
	if *scenario == "all" || *scenario == "mixed" {
		scenarioMixedUsers(*concurrency)
	}
}
