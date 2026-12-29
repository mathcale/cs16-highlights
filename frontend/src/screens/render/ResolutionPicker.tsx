import Box from '@mui/material/Box';
import FormControl from '@mui/material/FormControl';
import FormControlLabel from '@mui/material/FormControlLabel';
import FormLabel from '@mui/material/FormLabel';
import Radio from '@mui/material/Radio';
import RadioGroup from '@mui/material/RadioGroup';

import { PRESETS, setPreset, useStore } from '../../store';
import { picked, raised } from '../../theme';

export function ResolutionPicker({ disabled = false }: { disabled?: boolean }) {
  const preset = useStore((s) => s.preset);

  return (
    <FormControl component="fieldset" disabled={disabled}>
      <FormLabel
        component="legend"
        sx={{ mb: 0.75, color: 'text.secondary', '&.Mui-focused': { color: 'text.secondary' } }}
      >
        Resolution
      </FormLabel>

      <RadioGroup
        row
        name="resolution"
        value={preset}
        onChange={(e) => setPreset(e.target.value)}
        sx={{ gap: 1 }}
      >
        {PRESETS.map((p) => (
          <FormControlLabel
            key={p.id}
            value={p.id}
            control={<Radio size="small" />}
            label={
              <Box component="span" sx={{ display: 'flex', flexDirection: 'column' }}>
                <Box component="span" sx={{ fontSize: '0.9375rem', fontWeight: 600 }}>
                  {p.name}
                </Box>

                <Box component="span" sx={{ color: 'text.secondary', fontSize: '0.75rem' }}>
                  {p.detail}
                </Box>
              </Box>
            }
            sx={{
              m: 0,
              gap: 0.5,
              minWidth: 196,
              py: 0.5,
              pl: 0.5,
              pr: 1.5,
              borderRadius: '2px',
              bgcolor: p.id === preset ? 'well.row' : 'background.paper',
              boxShadow: p.id === preset ? picked : raised,
              opacity: disabled ? 0.55 : 1,
            }}
          />
        ))}
      </RadioGroup>
    </FormControl>
  );
}
