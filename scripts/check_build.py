#!/usr/bin/env python3
import json, sys

resp = json.loads('{}')

try:
    data = json.loads(sys.stdin.read())
    for job in data.get('jobs', []):
        print(f'Job: {job["name"]} status={job["status"]}')
        for step in job.get('steps', []):
            c = step.get('conclusion') or ''
            s = step.get('status') or ''
            if c == 'success': icon = 'OK'
            elif s == 'in_progress': icon = 'RUN'
            elif c == 'failure': icon = 'FAIL'
            else: icon = 'WAIT'
            print(f'  {icon} {step["name"]} ({s}/{c})')
except Exception as e:
    print(f'Error parsing: {e}')