package guard

import "github.com/ultradevx/oopsdex/internal/handbook"

// AntivirusGuide gives the steps to get an antivirus program that Oopsdex can ask about a file, or to turn it on. nil
// if the handbook has none for this system.
func AntivirusGuide(guides []handbook.Guide) *handbook.Guide {
	_, systems := protectionLooks()
	return antivirusGuide(guides, systems)
}

func antivirusGuide(guides []handbook.Guide, systems []string) *handbook.Guide {
	if g := guideFor(guides, systems, handbook.GuideScanner); g != nil {
		return g
	}
	return guideFor(guides, systems, "antivirus")
}

// AntivirusGuide gives these steps if no antivirus program could look at this program, and otherwise nil.
func (p Program) AntivirusGuide(guides []handbook.Guide) *handbook.Guide {
	if !p.Scan.silent() || !p.Scan.NoAntivirus {
		return nil
	}
	return AntivirusGuide(guides)
}

// AntivirusGuide gives these steps if no antivirus program could look at anything in this scan, and otherwise nil.
func (r Report) AntivirusGuide(guides []handbook.Guide) *handbook.Guide {
	if !r.NoAntivirus {
		return nil
	}
	return AntivirusGuide(guides)
}

// ScannerGuide gives the steps for a program that can look at files, if the antivirus program of this check can't be
// asked about a file. That is so on macOS. Otherwise nil.
func (c Check) ScannerGuide(guides []handbook.Guide) *handbook.Guide {
	if c.ID != "antivirus" || c.Guide == nil {
		return nil
	}
	return handbook.FindGuide(guides, "guides/"+c.Guide.Folder()+"/"+handbook.GuideScanner)
}
