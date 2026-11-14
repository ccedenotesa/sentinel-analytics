#!/usr/bin/env python3
"""Pruebas de scripts/lab-report.py con datos sintéticos (sin Docker ni base de datos).

Ejecutar: python3 scripts/test_lab_report.py
"""
import importlib.util
import os
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
spec = importlib.util.spec_from_file_location("lab_report", os.path.join(HERE, "lab-report.py"))
lr = importlib.util.module_from_spec(spec)
spec.loader.exec_module(lr)

KALI = "192.168.100.30"


def case(name, rep, rule, start, end):
    return {"case": name, "rep": str(rep), "attacker_ip": KALI, "expected_rule": rule,
            "start": f"2026-11-13T{start}-05:00", "end": f"2026-11-13T{end}-05:00"}


def log(hms, rule, msg):
    return f"2026-11-13T{hms}.000000000Z 2026/11/13 {hms} engine.go:77: [alert] {rule}: {msg}"


def first_line(hms):
    return f"2026-11-13T{hms}.000000000Z 2026/11/13 {hms} main.go:23: === Sentinel Analytics EC v2.1.0 ==="


class LabReportTest(unittest.TestCase):
    def run_eval(self, cases, lines, grace=60):
        alerts, coverage = lr.parse_alert_lines(lines)
        return lr.evaluate(cases, alerts, coverage, grace)

    def test_alert_is_not_counted_in_previous_repetition(self):
        # P4 r2 sin alerta propia; la alerta de r3 cae dentro del margen de gracia de r2.
        cases = [case("P4", 2, "brute_force", "01:00:29", "01:01:46"),
                 case("P4", 3, "brute_force", "01:02:30", "01:03:46")]
        lines = [first_line("05:50:00"),
                 log("06:02:30", "brute_force", f"ALERTA: Posible brute-force detectado desde {KALI} (5 intentos fallidos)"),
                 first_line("06:10:00")]
        rows = self.run_eval(cases, lines)
        self.assertEqual(rows[0]["detectado"], "no")
        self.assertEqual(rows[1]["detectado"], "si")

    def test_p7_requires_the_sudo_alert(self):
        cases = [case("P7", 1, "off_hours_access", "01:18:58", "01:18:59")]
        only_login = [first_line("06:00:00"),
                      log("06:18:58", "off_hours_access", f"Acceso fuera de horario: analista desde {KALI} a las 01:18"),
                      first_line("06:30:00")]
        self.assertEqual(self.run_eval(cases, only_login)[0]["detectado"], "no")
        with_sudo = only_login[:2] + [
            log("06:18:59", "off_hours_access", "Acceso fuera de horario: analista (sudo local) a las 01:18"),
            first_line("06:30:00")]
        row = self.run_eval(cases, with_sudo)[0]
        self.assertEqual(row["detectado"], "si")
        self.assertEqual(row["latencia_s"], "1.0")

    def test_p6_still_matches_by_ip(self):
        cases = [case("P6", 1, "off_hours_access", "01:13:22", "01:13:23")]
        lines = [first_line("06:00:00"),
                 log("06:13:22", "off_hours_access", f"Acceso fuera de horario: analista desde {KALI} a las 01:13"),
                 first_line("06:30:00")]
        self.assertEqual(self.run_eval(cases, lines)[0]["detectado"], "si")

    def test_window_outside_log_coverage_is_no_data(self):
        # P3 ejecutado antes del inicio del registro: no puede contar como 0 falsos positivos.
        cases = [{"case": "P3", "rep": "1", "attacker_ip": KALI, "expected_rule": "",
                  "start": "2026-11-10T03:08:28-05:00", "end": "2026-11-10T03:08:31-05:00"}]
        lines = [first_line("05:50:00")]  # el registro empieza el 13-nov
        row = self.run_eval(cases, lines)[0]
        self.assertEqual(row["detectado"], "sin_datos")
        self.assertEqual(row["falsos_pos"], "")

    def test_baseline_with_coverage_reports_false_positives(self):
        cases = [{"case": "P3", "rep": "1", "attacker_ip": KALI, "expected_rule": "",
                  "start": "2026-11-13T10:00:00-05:00", "end": "2026-11-13T10:00:05-05:00"}]
        lines = [first_line("14:00:00"),
                 log("15:00:01", "off_hours_access", f"Acceso fuera de horario: analista desde {KALI} a las 10:00"),
                 first_line("16:00:00")]
        row = self.run_eval(cases, lines)[0]
        self.assertEqual(row["detectado"], "n/a")
        self.assertEqual(row["falsos_pos"], 1)

    def test_resilience_repetitions_are_excluded_from_summary(self):
        rows = [{"caso": "P5", "rep": "1", "detectado": "si", "latencia_s": "0.4", "falsos_pos": 0},
                {"caso": "P5", "rep": "9", "detectado": "no", "latencia_s": "", "falsos_pos": 0}]
        s = lr.summarize(rows)["P5"]
        self.assertEqual((s["detectados"], s["evaluados"]), (1, 1))


if __name__ == "__main__":
    unittest.main(verbosity=2)
