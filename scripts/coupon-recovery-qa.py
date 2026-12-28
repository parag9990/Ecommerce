"""Run against an unused local one-use QA coupon with a 299 INR minor-unit discount."""
import concurrent.futures
import json
import re
import sys
import threading
import uuid
from urllib import request, error

coupon = sys.argv[1]
if not re.fullmatch(r"coupon_qa_[a-zA-Z0-9_]+", coupon):
    sys.exit("Expected disposable coupon_qa_ ID")
run = uuid.uuid4().hex
buyer = "user_qa_" + run
gate = threading.Barrier(8)


def post(action, index):
    order = f"ord_qa_{run}_{index}"
    data = dict(order_id=order, user_id=buyer)
    if action == "redemptions":
        data.update(coupon_id=coupon, currency="INR", discount_amount=299, request_id=order)
    url = "http://127.0.0.1:8087/internal/v1/cms/coupons/" + action
    req = request.Request(url, json.dumps(data).encode(), {"Content-Type": "application/json"})
    try:
        with request.urlopen(req, timeout=10) as response:
            return response.status
    except error.HTTPError as exc:
        return exc.code


def compete(index):
    gate.wait(timeout=10)
    return post("redemptions", index)


try:
    with concurrent.futures.ThreadPoolExecutor(8) as pool:
        results = list(pool.map(compete, range(8)))
    print("Concurrent uses", results)
    assert results.count(201) == 1 and all(n in (201, 409, 412, 422) for n in results)
    winner = results.index(201)
    assert post("redemptions", winner) in (200, 201)
    assert post("restore", winner) == post("restore", winner) == 200
    assert post("restore", 8) == 200
    late = post("redemptions", 8)
    print("Late redemption", late)
    assert late in (409, 412, 422)
    assert post("redemptions", 9) == 201
    print("Replay, repeated restore, late request and reuse passed")
finally:
    for i in range(10):
        if post("restore", i) != 200:
            raise RuntimeError(f"Restore failed for test order {run}_{i}")
