# Go callback retry demo / 回调重试演示
Run `go test -race -v .` then `go run .` in this folder. In a second terminal run twice:

    curl -i http://127.0.0.1:8091/events -d '{"id":"a","order":"o","cents":100}'

First submission returns 201, identical retries 200. Change cents to 101 for 409. Invalid input returns 400. The test sends 100 concurrent copies and expects only one creation.

仅演示单进程内存去重，重启清空，未实现验签、持久化或真实支付。多实例部署需要数据库唯一约束和业务事务。
Local demo only. In-memory state resets on restart. No authentication, persistence or payment processing.
