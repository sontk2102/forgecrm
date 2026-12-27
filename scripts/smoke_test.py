#!/usr/bin/env python3
"""ForgeCRM end-to-end smoke test against a running API + worker.

Usage: python3 scripts/smoke_test.py [base_url]
Covers login, tenant isolation, RBAC/data scope, dedupe, assignment
strategies, lead conversion, deal state machine, automation via
outbox/worker, CSV import, ticket SLA, dashboard/search/audit/outbox.
"""
import json
import sys
import time
import urllib.error
import urllib.request
import uuid

BASE = sys.argv[1] if len(sys.argv) > 1 else "http://127.0.0.1:18080"
RUN = uuid.uuid4().hex[:8]
passed = 0
failed = []


def call(method, path, token=None, body=None):
    req = urllib.request.Request(BASE + path, method=method)
    data = None
    if body is not None:
        data = json.dumps(body).encode()
        req.add_header("Content-Type", "application/json")
    if token:
        req.add_header("Authorization", "Bearer " + token)
    try:
        with urllib.request.urlopen(req, data=data, timeout=10) as resp:
            return resp.status, json.loads(resp.read() or b"{}")
    except urllib.error.HTTPError as e:
        return e.code, json.loads(e.read() or b"{}")


def check(name, condition, detail=""):
    global passed
    if condition:
        passed += 1
        print(f"PASS {name}")
    else:
        failed.append(name)
        print(f"FAIL {name} {detail}")


def login(email):
    status, body = call("POST", "/api/v1/auth/login",
                        body={"email": email, "password": "Forge@123"})
    assert status == 200, (email, status, body)
    return body["data"]["token"], body["data"]["user"]


def main():
    status, _ = call("GET", "/healthz")
    check("healthz", status == 200)
    status, _ = call("GET", "/readyz")
    check("readyz", status == 200)

    admin, admin_user = login("admin@forgecrm.vn")
    manager, _ = login("manager@forgecrm.vn")
    sales1, sales1_user = login("sales1@forgecrm.vn")
    sales2, _ = login("sales2@forgecrm.vn")
    support, _ = login("support@forgecrm.vn")
    lotus, _ = login("admin@lotus.vn")
    check("login all demo roles", True)

    status, body = call("POST", "/api/v1/auth/login",
                        body={"email": "admin@forgecrm.vn", "password": "sai"})
    check("wrong password 401", status == 401, str(body))
    status, _ = call("GET", "/api/v1/contacts")
    check("no token 401", status == 401)

    # Tenant isolation: lotus admin cannot see ForgeTech contact.
    status, _ = call("GET", "/api/v1/contacts/ct_anh", token=lotus)
    check("cross-tenant contact 404", status == 404, str(status))
    status, body = call("GET", "/api/v1/contacts", token=lotus)
    emails = [c["email"] for c in body["data"]]
    check("lotus list only own tenant",
          all("vinmart" not in e for e in emails), str(emails))

    # Data scope: sales2 cannot see sales1's contact ct_anh.
    status, _ = call("GET", "/api/v1/contacts/ct_anh", token=sales2)
    check("sales data scope 404", status == 404, str(status))
    status, _ = call("GET", "/api/v1/contacts/ct_anh", token=sales1)
    check("owner sales can read own contact", status == 200)
    status, _ = call("POST", "/api/v1/contacts", token=support, body={
        "first_name": "X", "email": f"x{RUN}@example.vn"})
    check("support cannot create contact 403", status == 403, str(status))
    status, _ = call("GET", "/api/v1/audit-logs", token=sales1)
    check("sales cannot read audit 403", status == 403)

    # Contact create + dedupe.
    email = f"smoke{RUN}@example.vn"
    status, body = call("POST", "/api/v1/contacts", token=admin, body={
        "first_name": "Smoke", "last_name": "Test", "email": email,
        "phone": "0907" + str(int(RUN, 16) % 1000000).zfill(6), "tags": ["smoke"],
        "custom_fields": {"segment": "test"}})
    check("create contact", status == 201, str(body))
    contact_id = body["data"]["id"]
    status, body = call("POST", "/api/v1/contacts", token=admin, body={
        "first_name": "Trung", "email": email})
    check("duplicate contact email 409", status == 409, str(body))
    status, body = call("GET", f"/api/v1/contacts?q={email}", token=admin)
    check("search contacts", status == 200 and body["meta"]["total"] == 1, str(body))

    # Assignment strategies.
    for strategy, territory in [("round_robin", ""), ("least_loaded", ""),
                                ("territory", "TP.HCM")]:
        status, body = call("POST", "/api/v1/leads", token=manager, body={
            "first_name": "Lead", "last_name": strategy,
            "email": f"lead-{strategy}-{RUN}@example.vn",
            "source": "website", "territory": territory,
            "assignment_strategy": strategy})
        check(f"lead assignment {strategy}",
              status == 201 and body["data"]["assigned_to"] != "", str(body))
        if strategy == "territory":
            check("territory assigns TP.HCM sales",
                  body["data"]["assigned_name"] == "Phạm Ngọc Anh", str(body))

    # Convert lead transaction + double convert conflict.
    status, body = call("POST", "/api/v1/leads", token=admin, body={
        "first_name": "Convert", "last_name": "Me",
        "email": f"convert{RUN}@example.vn", "company_name": f"Smoke Co {RUN}",
        "source": "referral"})
    lead_id = body["data"]["id"]
    status, body = call("POST", f"/api/v1/leads/{lead_id}/convert", token=admin,
                        body={"deal_title": "Smoke deal", "deal_value": 123000000})
    check("convert lead", status == 200 and body["data"]["deal_id"], str(body))
    deal_id = body["data"]["deal_id"]
    status, body = call("POST", f"/api/v1/leads/{lead_id}/convert", token=admin,
                        body={"deal_title": "Again", "deal_value": 1})
    check("double convert 409", status == 409, str(body))
    status, body = call("GET", f"/api/v1/deals/{deal_id}", token=admin)
    check("converted deal exists qualified",
          status == 200 and body["data"]["stage"] == "qualified", str(body))

    # Deal state machine: qualified -> negotiation skips proposal = 409.
    status, body = call("POST", f"/api/v1/deals/{deal_id}/stage", token=admin,
                        body={"stage": "negotiation"})
    check("deal skip stage 409", status == 409, str(body))
    status, body = call("POST", f"/api/v1/deals/{deal_id}/stage", token=admin,
                        body={"stage": "proposal"})
    check("deal valid transition", status == 200 and
          body["data"]["probability"] == 50, str(body))

    # Automation via outbox/worker: lead_created rule creates a task.
    status, body = call("POST", "/api/v1/leads", token=admin, body={
        "first_name": "Auto", "last_name": "Mation",
        "email": f"auto{RUN}@example.vn", "source": "website"})
    auto_lead = body["data"]["id"]
    deadline = time.time() + 15
    executions = []
    while time.time() < deadline:
        status, body = call("GET", "/api/v1/automation/executions?page_size=50",
                            token=admin)
        executions = body["data"]
        if any(e["status"] == "success" for e in executions):
            break
        time.sleep(1)
    check("automation executed via worker",
          any(e["status"] == "success" for e in executions), str(executions[:2]))
    tasks = []
    deadline = time.time() + 15
    while time.time() < deadline:
        status, body = call(
            "GET", f"/api/v1/activities?related_type=lead&related_id={auto_lead}",
            token=admin)
        tasks = [a for a in body["data"] if a["type"] == "task"]
        if tasks:
            break
        time.sleep(1)
    check("automation created exactly one task", len(tasks) == 1, str(body["data"]))

    # Import CSV: good + duplicate + error rows.
    csv_content = (
        "first_name,last_name,email,phone,company_name,title\n"
        f"Import,Good,import{RUN}@example.vn,0908{int(RUN, 16) % 100000:05d}1,Import Co {RUN},CEO\n"
        f"Import,Dup,{email},0908880002,,CTO\n"
        ",NoName,noname@example.vn,0908880003,,\n"
    )
    status, body = call("POST", "/api/v1/imports/contacts", token=admin,
                        body={"filename": "smoke.csv", "csv_content": csv_content})
    check("create import job", status == 201, str(body))
    job_id = body["data"]["id"]
    deadline = time.time() + 15
    job = {}
    while time.time() < deadline:
        status, body = call("GET", f"/api/v1/imports/{job_id}", token=admin)
        job = body["data"]
        if job["status"] in ("completed", "failed"):
            break
        time.sleep(1)
    check("import completed with report",
          job.get("status") == "completed" and job.get("success_rows") == 1
          and job.get("duplicate_rows") == 1 and job.get("error_rows") == 1,
          str(job))

    # Ticket SLA + state machine.
    status, body = call("POST", "/api/v1/tickets", token=support, body={
        "subject": f"Smoke ticket {RUN}", "priority": "urgent",
        "contact_id": contact_id})
    check("create urgent ticket with SLA",
          status == 201 and body["data"]["sla_due_at"], str(body))
    ticket_id = body["data"]["id"]
    status, body = call("POST", f"/api/v1/tickets/{ticket_id}/status",
                        token=support, body={"status": "closed"})
    check("ticket new->closed 409", status == 409, str(body))
    status, body = call("GET", "/api/v1/tickets?status=open", token=admin)
    overdue = [t for t in body["data"] if t["id"] == "tkt_01"]
    check("seed overdue ticket flagged",
          bool(overdue) and overdue[0]["overdue"] is True, str(body["data"][:2]))

    # Dashboard, search, audit, outbox, team, settings.
    status, body = call("GET", "/api/v1/dashboard", token=admin)
    check("dashboard kpis+funnel",
          status == 200 and body["data"]["kpis"]["contacts"] >= 7
          and len(body["data"]["funnel"]) == 6, str(body)[:200])
    status, body = call("GET", "/api/v1/search?q=VinMart", token=admin)
    check("global search", status == 200 and
          len(body["data"]["companies"]) >= 1, str(body))
    status, body = call("GET", "/api/v1/audit-logs", token=admin)
    check("audit logs recorded", status == 200 and body["meta"]["total"] >= 3)
    status, body = call("GET", "/api/v1/outbox", token=admin)
    processed = [e for e in body["data"] if e["status"] == "processed"]
    check("outbox processed by worker", len(processed) >= 1, str(body["data"][:2]))
    status, body = call("GET", "/api/v1/team", token=manager)
    check("team list", status == 200 and len(body["data"]) == 5, str(body))
    status, body = call("PUT", "/api/v1/settings", token=manager,
                        body={"assignment_strategy": "least_loaded"})
    check("manager cannot change settings 403", status == 403)
    status, body = call("PUT", "/api/v1/settings", token=admin,
                        body={"assignment_strategy": "least_loaded"})
    check("admin changes assignment strategy",
          status == 200 and body["data"]["assignment_strategy"] == "least_loaded")
    call("PUT", "/api/v1/settings", token=admin,
         body={"assignment_strategy": "round_robin"})

    print(f"\n{passed} passed, {len(failed)} failed")
    if failed:
        print("FAILED:", ", ".join(failed))
        sys.exit(1)


if __name__ == "__main__":
    main()
