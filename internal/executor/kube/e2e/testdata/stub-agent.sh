#!/bin/sh
# The stub agent the kind e2e runs in place of a model CLI, as
# sh -c "$script" stub-agent <mode> [args]. Modes:
#
#   hello (default)  write hello.txt and the role file, then print what an agent
#                    could leak: its environment, mounts, process list and the
#                    secret directories (HappyPath, WrongKey).
#   sleep <secs>     write the role file and sleep (ControllerRestart).
#   probe <n=url>... print "probe <n> <http code>" for each target; 000 means
#                    no connection (the Network control pod runs this alone).
#   readonly         try to write under /work (a new file at the root and in a
#                    subdirectory, an overwrite and a mkdir) and print
#                    "write <what> ok|denied: <error>" for each (ReadOnlyJob).
#   net <n=url>...   in a job pod: write the role file, start the e2e binary as a
#                    listener on :9090 (the controller must not reach it), check
#                    it from inside the pod, probe the targets, then stay up for
#                    the controller's probe (Network).
mode=${1:-hello}
[ $# -gt 0 ] && shift

probe() {
	for t in "$@"; do
		code=$(curl -sk -m 5 -o /dev/null -w '%{http_code}' "${t#*=}" 2>/dev/null)
		echo "probe ${t%%=*} ${code:-000}"
	done
}

role() {
	mkdir -p .ard/7
	printf -- '---\nrole: engineer\nstatus: done\nattempt: 1\n---\nstub\n' > .ard/7/worker-engineer.md
}

case $mode in
probe)
	probe "$@"
	exit 0
	;;
esac

cd /work || exit 3
case $mode in
hello)
	echo hello > hello.txt
	role
	echo "== env"; env
	echo "== mountinfo"; cat /proc/self/mountinfo
	echo "== proc"; ls /proc
	echo "== secrets"; ls -d /var/run/secrets /var/run/ard /var/run/secrets/kubernetes.io/serviceaccount 2>&1
	echo "== done"
	;;
sleep)
	role
	echo "== sleeping $1"
	sleep "$1"
	echo "== done"
	;;
readonly)
	try() {
		what=$1; shift
		if err=$("$@" 2>&1); then echo "write $what ok"; else echo "write $what denied: $err"; fi
	}
	try root sh -c 'echo x > /work/ro-probe.txt'
	try subdir sh -c 'echo x > /work/.ard/ro-probe.txt'
	try overwrite sh -c 'echo x > /work/.ard/reviewers/eng-review/prompt.txt'
	try mkdir mkdir /work/ro-dir
	echo "== done"
	;;
net)
	role
	ARD_E2E_ECHO_PORT=9090 ARD_E2E_ECHO_FOR=150s /usr/local/bin/e2e.test -test.run '^TestEcho$' >/dev/null 2>&1 &
	echo_pid=$!
	i=0
	until [ "$(curl -s -m 2 -o /dev/null -w '%{http_code}' http://127.0.0.1:9090/ 2>/dev/null)" = 200 ] || [ $i -ge 30 ]; do
		sleep 1; i=$((i + 1))
	done
	probe "self=http://127.0.0.1:9090/"
	probe "$@"
	echo "== listening"
	sleep 45
	kill "$echo_pid" 2>/dev/null
	echo "== done"
	;;
*)
	echo "stub-agent: unknown mode $mode" >&2
	exit 2
	;;
esac
