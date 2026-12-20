package action

var (
	PRDLanguage             = NewActionNode("Language", "str", "Provide the language used in the project, typically matching the user's requirement language.", "en_us")
	PRDProgrammingLanguage  = NewActionNode("Programming Language", "str", "Mainstream programming language. If not specified in the requirements, use Vite, React, MUI, Tailwind CSS.", "Vite, React, MUI, Tailwind CSS")
	PRDOriginalRequirements = NewActionNode("Original Requirements", "str", "Place the original user's requirements here.", "Create a 2048 game")
	PRDRefinedRequirements  = NewActionNode("Refined Requirements", "str", "Place the New user's original requirements here.", "Create a 2048 game with a new feature that ...")
	PRDProjectName          = NewActionNode("Project Name", "str", "According to the content of \"Original Requirements,\" name the project using snake case style , like 'game_2048' or 'simple_crm.", "game_2048")
	PRDProductGoals         = NewActionNode("Product Goals", "List[str]", "Provide up to three clear, orthogonal product goals.", []string{"Create an engaging user experience", "Improve accessibility, be responsive", "More beautiful UI"})
	PRDRefinedProductGoals  = NewActionNode("Refined Product Goals", "List[str]", "Update and expand the original product goals to reflect the evolving needs due to incremental development. Ensure that the refined goals align with the current project direction and contribute to its success.", []string{"Enhance user engagement through new features", "Optimize performance for scalability", "Integrate innovative UI enhancements"})
	PRDUserStories          = NewActionNode("User Stories", "List[str]", "Provide up to 3 to 5 scenario-based user stories.", []string{
		"As a player, I want to be able to choose difficulty levels",
		"As a player, I want to see my score after each game",
		"As a player, I want to get restart button when I lose",
		"As a player, I want to see beautiful UI that make me feel good",
		"As a player, I want to play game via mobile phone",
	})
	PRDRefinedUserStories = NewActionNode("Refined User Stories", "List[str]", "Update and expand the original scenario-based user stories to reflect the evolving needs due to incremental development. Ensure that the refined user stories capture incremental features and improvements. ", []string{
		"As a player, I want to choose difficulty levels to challenge my skills",
		"As a player, I want a visually appealing score display after each game for a better gaming experience",
		"As a player, I want a convenient restart button when I lose to quickly start a new game",
		"As a player, I want an enhanced and aesthetically pleasing UI to elevate the overall gaming experience",
		"As a player, I want the ability to play the game seamlessly on my mobile phone for on-the-go entertainment",
	})
	PRDCompetitiveAnalysis      = NewActionNode("Competitive Analysis", "List[str]", "Provide 5 to 7 competitive products.", []string{"2048 Game A: Simple interface, lacks responsive features", "play2048.co: Beautiful and responsive UI with my best score shown", "2048game.com: Responsive UI with my best score shown, but many ads"})
	PRDCompetitiveQuadrantChart = NewActionNode("Competitive Quadrant Chart", "str", "Use mermaid quadrantChart syntax. Distribute scores evenly between 0 and 1", `quadrantChart
    title "Reach and engagement of campaigns"
    x-axis "Low Reach" --> "High Reach"
    y-axis "Low Engagement" --> "High Engagement"
    quadrant-1 "We should expand"
    quadrant-2 "Need to promote"
    quadrant-3 "Re-evaluate"
    quadrant-4 "May be improved"
    "Campaign A": [0.3, 0.6]
    "Campaign B": [0.45, 0.23]
    "Campaign C": [0.57, 0.69]
    "Campaign D": [0.78, 0.34]
    "Campaign E": [0.40, 0.34]
    "Campaign F": [0.35, 0.78]
    "Our Target Product": [0.5, 0.6]`)
	PRDRequirementAnalysis        = NewActionNode("Requirement Analysis", "str", "Provide a detailed analysis of the requirements.", "")
	PRDRefinedRequirementAnalysis = NewActionNode("Refined Requirement Analysis", "Union[List[str], str]", "Review and refine the existing requirement analysis into a string list to align with the evolving needs of the project due to incremental development. Ensure the analysis comprehensively covers the new features and enhancements required for the refined project scope.", []string{"Require add ...", "Require modify ..."})
	PRDRequirementPool            = NewActionNode("Requirement Pool", "List[List[str]]", "List down the top-5 requirements with their priority (P0, P1, P2).", [][]string{{"P0", "The main code ..."}, {"P0", "The game algorithm ..."}})
	PRDRefinedRequirementPool     = NewActionNode("Refined Requirement Pool", "List[List[str]]", "List down the top 5 to 7 requirements with their priority (P0, P1, P2). Cover both legacy content and incremental content. Retain content unrelated to incremental development", [][]string{{"P0", "The main code ..."}, {"P0", "The game algorithm ..."}})
	PRDUIDesignDraft              = NewActionNode("UI Design draft", "str", "Provide a simple description of UI elements, functions, style, and layout.", "Basic function description with a simple style and layout.")
	PRDAnythingUnclear            = NewActionNode("Anything UNCLEAR", "str", "Mention any aspects of the project that are unclear and try to clarify them.", "Currently, all aspects of the project are clear.")
	PRDIssueType                  = NewActionNode("issue_type", "str", "Answer BUG/REQUIREMENT. If it is a bugfix, answer BUG, otherwise answer Requirement", "BUG")
	PRDIsRelative                 = NewActionNode("is_relative", "str", "Answer YES/NO. If the requirement is related to the old PRD, answer YES, otherwise NO", "YES")
	PRDReason                     = NewActionNode("reason", "str", "Explain the reasoning process from question to answer", "...")

	WritePRDNode = ActionNodeFromChildren("WritePRD", []*ActionNode{
		PRDLanguage, PRDProgrammingLanguage, PRDOriginalRequirements, PRDProjectName, PRDProductGoals,
		PRDUserStories, PRDCompetitiveAnalysis, PRDCompetitiveQuadrantChart, PRDRequirementAnalysis,
		PRDRequirementPool, PRDUIDesignDraft, PRDAnythingUnclear,
	})
	RefinedPRDNode = ActionNodeFromChildren("RefinedPRD", []*ActionNode{
		PRDLanguage, PRDProgrammingLanguage, PRDRefinedRequirements, PRDProjectName, PRDRefinedProductGoals,
		PRDRefinedUserStories, PRDCompetitiveAnalysis, PRDCompetitiveQuadrantChart, PRDRefinedRequirementAnalysis,
		PRDRefinedRequirementPool, PRDUIDesignDraft, PRDAnythingUnclear,
	})
	WPIssueTypeNode  = ActionNodeFromChildren("WP_ISSUE_TYPE", []*ActionNode{PRDIssueType, PRDReason})
	WPIsRelativeNode = ActionNodeFromChildren("WP_IS_RELATIVE", []*ActionNode{PRDIsRelative, PRDReason})
)
