/** A button that makes the video wears the video's gold. */
export const goldButton = {
  bgcolor: 'video.main',
  color: 'video.ink',
  '&:hover': { bgcolor: 'video.main', filter: 'brightness(1.08)' },
  '&.Mui-disabled': { bgcolor: 'video.main', color: 'video.ink', opacity: 0.45 },
};
