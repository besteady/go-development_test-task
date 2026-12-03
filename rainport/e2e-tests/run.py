#!/usr/bin/env python3
"""Run the rainport HTTP contract tests and print a score out of five."""

from concurrent.futures import ThreadPoolExecutor
from contextlib import contextmanager
from datetime import datetime, timezone
from http.client import HTTPConnection, HTTPException
from pathlib import Path
from tempfile import TemporaryDirectory
from urllib.parse import quote, urlencode
from uuid import UUID, uuid4
import json
import os
import re
import signal
import subprocess
import time

ROOT = Path(__file__).resolve().parents[1]
REPORTS = "/v1/rainReports"
FIXTURE_CELL = "s01mt"  # Cell containing the default coordinates (1, 2).
ALICE = "37f27175-82b5-48ef-a45b-ea97d2aba445"
BOB = "8cad5673-6cd8-4bea-88c7-c78d727bbbba"
CAROL = "0ff89647-fda5-4afe-b95e-74c3efd3ffae"
SECOND = 10**9
NAME_PREFIX = "user-report_"
REPORT_NAME = re.compile(r"user-report_[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}")
TIMESTAMP = re.compile(r"([0-9T:-]+)(?:\.([0-9]{1,9}))?(?:Z|\+00:00)")
FIXTURE_NAME = NAME_PREFIX + "ee925f7e-8754-45ab-8c75-0f47e2d59ca1"
MISSING_NAME = NAME_PREFIX + "6d5f633c-2402-4763-8e92-a537fd24bca1"
INVALID_NAMES = (
    "abc", "r1", FIXTURE_NAME[len(NAME_PREFIX):], NAME_PREFIX, FIXTURE_NAME[:-1],
    FIXTURE_NAME + "0", FIXTURE_NAME.replace("ee92", "ge92"),
    FIXTURE_NAME.replace("-", "", 1), FIXTURE_NAME + " ", "USER-REPORT_" + FIXTURE_NAME[len(NAME_PREFIX):],
    "rainReports/" + FIXTURE_NAME,
)


class StartupError(RuntimeError):
    pass


def check(condition, message):
    if not condition:
        raise AssertionError(message)


def parse_time(value):
    match = TIMESTAMP.fullmatch(value)
    check(match, f"invalid UTC createTime: {value!r}")
    stamp, fraction = match.groups()
    seconds = datetime.fromisoformat(stamp).replace(tzinfo=timezone.utc).timestamp()
    return int(seconds) * SECOND + int((fraction or "").ljust(9, "0"))


def new_report_name():
    return NAME_PREFIX + str(uuid4())


def create_body(lat=1, lon=2, name=None, **fields):
    name = new_report_name() if name is None else name
    return json.dumps({"name": name, "latitude": lat, "longitude": lon, **fields})


def uppercase_report_uuid(name):
    return NAME_PREFIX + name[len(NAME_PREFIX):].upper()


class API:
    def request(self, method, path=REPORTS, body="", users=None):
        if users is None:
            users = (ALICE,) if method in ("POST", "DELETE") else ()
        data = body.encode("utf-8")
        connection = HTTPConnection(self.host, self.port, timeout=5)
        try:
            connection.putrequest(method, path)
            for user in users:
                connection.putheader("X-User-ID", user)
            if data or method == "POST":
                connection.putheader("Content-Type", "application/json")
                connection.putheader("Content-Length", str(len(data)))
            connection.endheaders(data)
            response = connection.getresponse()
            return response.status, response.getheader("Content-Type", ""), response.read()
        finally:
            connection.close()

    def post_report(self, body, users=(ALICE,)):
        before = time.time_ns()
        response = self.request("POST", body=body, users=users)
        after = time.time_ns()
        created = report(json_response(response, 200))
        check(before - SECOND <= created["createTime"] <= after + SECOND,
              f"incorrect creation time: {created}")
        return created

    def create(self, lat=1, lon=2, user=ALICE, name=None):
        name = new_report_name() if name is None else name
        created = self.post_report(create_body(lat, lon, name), (user,))
        check(created["name"] == name.lower(), f"incorrect report name: {created}")
        check(created["userId"] == user, f"incorrect identity: {created}")
        check((created["latitude"], created["longitude"]) == (lat, lon), f"incorrect coordinates: {created}")
        return created

    def reports(self, geohash=FIXTURE_CELL, users=()):
        query = urlencode({"geohash": geohash})
        path = f"{REPORTS}?{query}"
        values = json_response(self.request("GET", path, users=users), 200, list)
        entries = [report(value) for value in values]
        check(len({entry["name"] for entry in entries}) == len(entries), "duplicate reports in the list")
        return entries

    def delete(self, entry, user=ALICE):
        response = self.request("DELETE", f"{REPORTS}/{entry['name']}", users=(user,))
        check(json_response(response, 200) == {}, "DELETE must return {}")


@contextmanager
def running_server():
    with TemporaryDirectory(prefix="rainport-e2e-") as directory:
        path = Path(directory)
        api = API()
        log_path = path / "server.log"
        env = dict(os.environ, RAINPORT_ADDR="127.0.0.1:0")
        try:
            with log_path.open("wb") as output:
                process = subprocess.Popen(
                    ["make", "run"], cwd=ROOT, env=env, stdout=output,
                    stderr=subprocess.STDOUT, start_new_session=True,
                )
        except OSError as exc:
            raise StartupError(f"make run: {exc}") from exc
        try:
            deadline = time.monotonic() + 45
            while True:
                log = log_path.read_text(encoding="utf-8", errors="replace")
                address = re.search(r"Listening on (127\.0\.0\.1):(\d+)\n", log)
                if address:
                    api.host, port = address.groups()
                    api.port = int(port)
                    break
                if process.poll() is not None:
                    raise StartupError(f"make run exited with {process.returncode}\n{log}")
                if time.monotonic() >= deadline:
                    raise StartupError(f"make run did not listen within 45 seconds\n{log}")
                time.sleep(0.02)
            yield api
        finally:
            try:
                os.killpg(process.pid, signal.SIGKILL)
            except ProcessLookupError:
                pass
            process.wait(timeout=5)


def json_response(response, expected, body_type=dict):
    status, content_type, body = response
    check(status == expected, f"HTTP {status}, expected {expected}: {body.decode(errors='replace')}")
    check(content_type.split(";", 1)[0].strip().lower() == "application/json", f"wrong Content-Type: {content_type!r}")
    value = json.loads(body)
    check(isinstance(value, body_type), f"expected JSON {body_type.__name__}: {value!r}")
    return value


def error(response, http_status, status):
    payload = json_response(response, http_status)
    value = payload["error"]
    check(value.get("code") == http_status and value.get("status") == status, f"wrong error status: {payload}")
    message = value.get("message")
    check(isinstance(message, str) and message.strip(), f"missing message: {payload}")
    check(any(detail.get("@type") == "type.googleapis.com/google.rpc.ErrorInfo"
              and detail.get("reason") and detail.get("domain")
              for detail in value.get("details", [])), f"missing ErrorInfo: {payload}")


def report(value):
    check(REPORT_NAME.fullmatch(value["name"]), f"invalid report name: {value}")
    user = value["userId"]
    check(str(UUID(user)) == user and "ownerId" not in value, f"expected canonical userId: {value}")
    check(type(value["latitude"]) in (int, float) and type(value["longitude"]) in (int, float),
          f"missing or invalid coordinates: {value}")
    return dict(value, createTime=parse_time(value["createTime"]))


def same_reports(actual, expected):
    by_name = {value["name"]: value for value in actual}
    check(len(actual) == len(expected) and by_name == {value["name"]: value for value in expected},
          f"reports {actual!r}, expected {expected!r}")


def create_happy(api):
    api.create(55.75, 37.61, name=FIXTURE_NAME)


def create_boundary_coordinates(api):
    for lat, lon in ((0, 0), (-90, -180), (90, 180), (-90, 180), (90, -180), (0, 180), (-33.86, 151.2)):
        api.create(lat, lon)


def create_name_uniqueness(api):
    with ThreadPoolExecutor(max_workers=12) as executor:
        entries = list(executor.map(lambda _: api.create(), range(12)))
    check(len({entry["name"] for entry in entries}) == len(entries), "concurrent POST requests reused a name")

    body = create_body(name=FIXTURE_NAME)
    with ThreadPoolExecutor(max_workers=2) as executor:
        responses = sorted(executor.map(lambda _: api.request("POST", body=body), range(2)),
                           key=lambda response: response[0])
    winner = report(json_response(responses[0], 200))
    check(winner["name"] == FIXTURE_NAME, f"server replaced the name: {winner}")
    error(responses[1], 409, "ALREADY_EXISTS")
    conflict = create_body(1.001, 2.001, uppercase_report_uuid(FIXTURE_NAME))
    error(api.request("POST", body=conflict, users=(BOB,)), 409, "ALREADY_EXISTS")
    same_reports(api.reports(), [*entries, winner])


def create_server_fields(api):
    client_fields = {"userId": CAROL, "createTime": "1970-01-01T00:00:00Z", "extra": True}
    first = api.post_report(create_body(name=FIXTURE_NAME, **client_fields))
    check(first["name"] == FIXTURE_NAME and first["userId"] == ALICE,
          f"client overwrote a server field: {first}")
    body = create_body(name=uppercase_report_uuid(MISSING_NAME), **client_fields)
    second = api.post_report(body, (BOB,))
    check(second["name"] == MISSING_NAME and second["userId"] == BOB,
          f"second POST ignored its name or user: {second}")
    third = api.post_report(create_body(**client_fields), (f" {ALICE.upper()} ",))
    check(third["userId"] == ALICE, f"expected canonical userId: {third}")


def delete_existing(api):
    created = api.create(name=FIXTURE_NAME)
    name = uppercase_report_uuid(created["name"])
    response = api.request("DELETE", f"{REPORTS}/{name}", users=(ALICE.upper(),))
    check(json_response(response, 200) == {}, "DELETE must return {}")
    error(api.request("DELETE", f"{REPORTS}/{created['name']}"), 404, "NOT_FOUND")


def delete_missing_and_repeated(api):
    entry = api.create()
    error(api.request("DELETE", f"{REPORTS}/{MISSING_NAME}"), 404, "NOT_FOUND")
    api.delete(entry)
    error(api.request("DELETE", f"{REPORTS}/{entry['name']}"), 404, "NOT_FOUND")
    body = create_body(name=entry["name"])
    error(api.request("POST", body=body), 409, "ALREADY_EXISTS")
    same_reports(api.reports(), [])


def delete_preserves_others(api):
    first = api.create(1, 2, BOB)
    middle = api.create(1.001, 2.001)
    last = api.create(1.002, 2.002, CAROL)
    api.delete(middle)
    same_reports(api.reports(), [first, last])


def delete_invalid_name(api):
    keep = api.create()
    for name in INVALID_NAMES:
        error(api.request("DELETE", f"{REPORTS}/{quote(name, safe='')}"), 400, "INVALID_ARGUMENT")
        same_reports(api.reports(), [keep])


INVALID_USERS = (
    (), ("",), ("   ",), ("alice",), ("z" + ALICE[1:],), (ALICE.replace("-", ":"),),
    (ALICE.replace("-", ""),), ("urn:uuid:" + ALICE,), (f"{ALICE}, {BOB}",), (ALICE, BOB), (ALICE, ALICE),
)


def create_requires_user(api):
    keep = api.create()
    for users in INVALID_USERS:
        for body in (create_body(), "{", "{}"):
            error(api.request("POST", body=body, users=users), 401, "UNAUTHENTICATED")
            same_reports(api.reports(), [keep])


def delete_requires_user(api):
    keep = api.create()
    for users in INVALID_USERS:
        for path in (f"{REPORTS}/{keep['name']}", f"{REPORTS}/abc", f"{REPORTS}/{MISSING_NAME}"):
            error(api.request("DELETE", path, users=users), 401, "UNAUTHENTICATED")
            same_reports(api.reports(), [keep])


def delete_foreign_report(api):
    foreign = api.create()
    own = api.create(1.001, 2.001, BOB)
    error(api.request("DELETE", f"{REPORTS}/{foreign['name']}", users=(BOB,)), 403, "PERMISSION_DENIED")
    same_reports(api.reports(), [foreign, own])


def user_cannot_be_spoofed(api):
    foreign = api.create()
    own = api.create(1.001, 2.001, BOB)
    path = f"{REPORTS}/{foreign['name']}"
    claim = json.dumps({"userId": ALICE})
    query = "?" + urlencode({"userId": ALICE})
    for suffix, body in (("", claim), (query, ""), (query, claim)):
        error(api.request("DELETE", path + suffix, body, users=(BOB,)), 403, "PERMISSION_DENIED")
        same_reports(api.reports(), [foreign, own])
    body = create_body(userId=ALICE)
    error(api.request("POST", body=body, users=()), 401, "UNAUTHENTICATED")
    same_reports(api.reports(), [foreign, own])


def list_geohash(api):
    exact = api.create(57.64911, 10.40744)
    same_six = api.create(57.65, 10.408, BOB)
    same_five = api.create(57.652, 10.40744, CAROL)
    api.create(57.64, 10.42)
    origin = api.create(0, 0)
    api.create(0, -0.000001)

    same_reports(api.reports("u4pru"), [exact, same_six, same_five])
    same_reports(api.reports("u4pruy"), [exact, same_six])
    same_reports(api.reports("u4pruyd"), [exact])
    same_reports(api.reports("s000000"), [origin])


def list_current_state(api):
    first = api.create()
    second = api.create()
    same_reports(api.reports(), [first, second])
    api.delete(first)
    replacement = api.create()
    same_reports(api.reports(), [second, replacement])


def list_empty_and_public(api):
    same_reports(api.reports(), [])
    first = api.create()
    second = api.create(1.001, 2.001, BOB)
    same_reports(api.reports("s0000"), [])
    same_reports(api.reports(), [first, second])
    same_reports(api.reports(users=(ALICE,)), [first, second])


def list_all_matches(api):
    wanted = [api.create(i / 100000, 0) for i in range(101)]
    outside = api.create(57.64911, 10.40744)
    same_reports(api.reports("s0000"), wanted)
    same_reports(api.reports("u4pruyd"), [outside])


def invalid_json(api):
    keep = api.create()
    body = create_body()
    bodies = (
        "", "   ", "{", "null", "[]", "42", "true", '"text"',
        f"{body} {{}}", f"{body} null", f"{body} garbage",
        create_body("1"), create_body(True), create_body({}), create_body(lon=[]),
        body.replace('"latitude": 1', '"latitude": 1e999'),
        body.replace('"latitude": 1', '"latitude": NaN'),
        create_body(name=42), create_body(name=[]), create_body(name={}),
    )
    for body in bodies:
        error(api.request("POST", body=body), 400, "INVALID_ARGUMENT")
        same_reports(api.reports(), [keep])


def invalid_create_fields(api):
    keep = api.create()
    bodies = ({}, {"latitude": 1}, {"longitude": 2},
              {"latitude": None, "longitude": 2}, {"latitude": 1, "longitude": None},
              {"latitude": None, "longitude": None})
    points = ((90.1, 0), (-90.1, 0), (0, 180.1), (0, -180.1))
    for payload in (*bodies, *({"latitude": lat, "longitude": lon} for lat, lon in points)):
        error(api.request("POST", body=json.dumps(dict(payload, name=FIXTURE_NAME))), 400, "INVALID_ARGUMENT")
        same_reports(api.reports(), [keep])
    without_name = {"latitude": 1, "longitude": 2}
    bad_name_bodies = [json.dumps(without_name)] + [
        json.dumps(dict(without_name, name=name)) for name in (None, "", *INVALID_NAMES)
    ]
    for body in bad_name_bodies:
        error(api.request("POST", body=body), 400, "INVALID_ARGUMENT")
        same_reports(api.reports(), [keep])


def invalid_list_parameters(api):
    error(api.request("GET"), 400, "INVALID_ARGUMENT")
    for value in ("", "u4pr", "u4pruyd0", "U4PRU", "u4pra", "u4pri", "u4prl", "u4pro", "u4pr!", " u4pru"):
        query = urlencode({"geohash": value})
        error(api.request("GET", f"{REPORTS}?{query}"), 400, "INVALID_ARGUMENT")
    for query in ("geohash=u4pru&geohash=u4pru", "geohash=%ZZ", urlencode({"filter": "within(0,0,100)"})):
        error(api.request("GET", f"{REPORTS}?{query}"), 400, "INVALID_ARGUMENT")


def http_contract(api):
    created = api.create(57.64911, 10.40744)
    geohash = "u4pruyd"
    same_reports(api.reports(geohash), [created])
    path = f"{REPORTS}/{created['name']}"
    error(api.request("DELETE", path, users=(BOB,)), 403, "PERMISSION_DENIED")
    same_reports(api.reports(geohash), [created])
    api.delete(created)
    same_reports(api.reports(geohash), [])
    check(api.request("GET", path)[0] == 405, "GET by name must return 405")
    check(api.request("PUT", body="{}")[0] == 405, "PUT collection must return 405")


GROUPS = {
    "Create": (create_happy, create_boundary_coordinates, create_name_uniqueness, create_server_fields),
    "Delete": (delete_existing, delete_missing_and_repeated, delete_preserves_others, delete_invalid_name),
    "Authorization": (create_requires_user, delete_requires_user, delete_foreign_report, user_cannot_be_spoofed),
    "List": (list_geohash, list_current_state, list_empty_and_public, list_all_matches),
    "Validation": (invalid_json, invalid_create_fields, invalid_list_parameters, http_contract),
}


def main():
    total = 0
    failed = []
    for group, cases in GROUPS.items():
        passed = 0
        for case in cases:
            try:
                with running_server() as api:
                    case(api)
            except StartupError as exc:
                print(f"Проверка прервана: {exc}")
                return 2
            except (AssertionError, KeyError, TypeError, ValueError, OSError, HTTPException, subprocess.SubprocessError) as exc:
                failed.append(f"{case.__name__}: {exc}")
            else:
                passed += 1
        total += passed
        print(f"{group}: {passed / 4:.2f} / 1.00", flush=True)
    print(f"Итого: {total / 4:.2f} / 5.00")
    for line in failed:
        print(f"  {line}")
    return int(bool(failed))


if __name__ == "__main__":
    raise SystemExit(main())
