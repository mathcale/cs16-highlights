package main

func (s *CLISuite) TestAnalyzeDetailNeedsJSON() {
	s.Run("should reject -detail without -json", func() {
		s.Equal(exitUsage, s.run("analyze", "-detail", "nope"))
		s.Contains(s.stderr.String(), "-detail needs -json")
	})

	s.Run("should accept -detail with -json", func() {
		s.SetupTest()

		s.Equal(exitRuntime, s.run("analyze", "-json", "-detail", "-dir", "/x", "nope"))
		s.NotContains(s.stderr.String(), "-detail needs -json")
	})
}
