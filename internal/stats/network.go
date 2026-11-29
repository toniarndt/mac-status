package stats

/*
#include <stdlib.h>
#include <sys/types.h>
#include <sys/socket.h>
#include <sys/sysctl.h>
#include <net/if.h>
#include <net/route.h>

// Writes bytes received and sent since boot, summed over all non-loopback
// interfaces. NET_RT_IFLIST2 gives 64-bit counters (getifaddrs only 32-bit).
static int readNetworkBytes(unsigned long long *received, unsigned long long *sent) {
	int mib[] = {CTL_NET, PF_ROUTE, 0, 0, NET_RT_IFLIST2, 0};
	size_t size;
	if (sysctl(mib, 6, NULL, &size, NULL, 0) != 0) {
		return -1;
	}
	char *buffer = malloc(size);
	if (buffer == NULL) {
		return -1;
	}
	if (sysctl(mib, 6, buffer, &size, NULL, 0) != 0) {
		free(buffer);
		return -1;
	}
	*received = 0;
	*sent = 0;
	char *next = buffer;
	while (next < buffer + size) {
		struct if_msghdr *header = (struct if_msghdr *)next;
		if (header->ifm_msglen == 0) {
			break;
		}
		next += header->ifm_msglen;
		if (header->ifm_type != RTM_IFINFO2) {
			continue;
		}
		struct if_msghdr2 *info = (struct if_msghdr2 *)header;
		if (info->ifm_flags & IFF_LOOPBACK) {
			continue;
		}
		*received += info->ifm_data.ifi_ibytes;
		*sent += info->ifm_data.ifi_obytes;
	}
	free(buffer);
	return 0;
}
*/
import "C"

import "errors"

type networkBytes struct {
	received uint64
	sent     uint64
}

// readNetwork sums all non-loopback interfaces.
// shortcut: VPN traffic counts twice (tunnel + physical interface); pick one interface if that matters.
func readNetwork() (networkBytes, error) {
	var received, sent C.ulonglong
	if C.readNetworkBytes(&received, &sent) != 0 {
		return networkBytes{}, errors.New("read network bytes: sysctl NET_RT_IFLIST2 failed")
	}
	return networkBytes{received: uint64(received), sent: uint64(sent)}, nil
}

// bytesPerSecond returns 0 when the counter went backwards, e.g. after an interface reset.
func bytesPerSecond(previous, current uint64, seconds float64) float64 {
	if current < previous || seconds <= 0 {
		return 0
	}
	return float64(current-previous) / seconds
}
