package movie

import "time"

const LastIDMaxTime = 60 * time.Second

func CalculateMaxTime(from, to int) time.Duration {
	if (to-from+1)*2 < 40 {
		return 40 * time.Second
	}
	if (to-from+1)*2 > 600 {
		return 600 * time.Second
	}

	return time.Duration((to-from+1)*2) * time.Second
}
