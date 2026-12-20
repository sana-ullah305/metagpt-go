package action

const (
	mmc1 = "classDiagram\n    class Main {\n        -SearchEngine search_engine\n        +main() str\n    }\n    class SearchEngine {\n        -Index index\n        -Ranking ranking\n        -Summary summary\n        +search(query: str) str\n    }\n    class Index {\n        -KnowledgeBase knowledge_base\n        +create_index(data: dict)\n        +query_index(query: str) list\n    }\n    class Ranking {\n        +rank_results(results: list) list\n    }\n    class Summary {\n        +summarize_results(results: list) str\n    }\n    class KnowledgeBase {\n        +update(data: dict)\n        +fetch_data(query: str) dict\n    }\n    Main --> SearchEngine\n    SearchEngine --> Index\n    SearchEngine --> Ranking\n    SearchEngine --> Summary\n    Index --> KnowledgeBase"
	mmc2 = "sequenceDiagram\n    participant M as Main\n    participant SE as SearchEngine\n    participant I as Index\n    participant R as Ranking\n    participant S as Summary\n    participant KB as KnowledgeBase\n    M->>SE: search(query)\n    SE->>I: query_index(query)\n    I->>KB: fetch_data(query)\n    KB-->>I: return data\n    I-->>SE: return results\n    SE->>R: rank_results(results)\n    R-->>SE: return ranked_results\n    SE->>S: summarize_results(ranked_results)\n    S-->>SE: return summary\n    SE-->>M: return summary"
)

var (
	DesignImplementationApproach             = NewActionNode("Implementation approach", "str", "Analyze the difficult points of the requirements, select the appropriate open-source framework.", "We will ...")
	DesignRefinedImplementationApproach      = NewActionNode("Refined Implementation Approach", "str", "Update and extend the original implementation approach to reflect the evolving challenges and requirements due to incremental development. Outline the steps involved in the implementation process with the detailed strategies.", "We will refine ...")
	DesignProjectName                        = NewActionNode("Project name", "str", "The project name with underline", "game_2048")
	DesignFileList                           = NewActionNode("File list", "List[str]", "Only need relative paths. Succinctly designate the correct entry file for your project based on the programming language: use main.js for JavaScript, main.py for Python, and so on for other languages.", []string{"a.js", "b.py", "c.css", "d.html"})
	DesignRefinedFileList                    = NewActionNode("Refined File list", "List[str]", "Update and expand the original file list including only relative paths. Up to 2 files can be added.Ensure that the refined file list reflects the evolving structure of the project.", []string{"main.py", "game.py", "new_feature.py"})
	DesignDataStructuresAndInterfaces        = NewActionNode("Data structures and interfaces", "Optional[str]", "Use mermaid classDiagram code syntax, including classes, method(__init__ etc.) and functions with type annotations, CLEARLY MARK the RELATIONSHIPS between classes, and comply with PEP8 standards. The data structures SHOULD BE VERY DETAILED and the API should be comprehensive with a complete design.", mmc1)
	DesignRefinedDataStructuresAndInterfaces = NewActionNode("Refined Data structures and interfaces", "str", "Update and extend the existing mermaid classDiagram code syntax to incorporate new classes, methods (including __init__), and functions with precise type annotations. Delineate additional relationships between classes, ensuring clarity and adherence to PEP8 standards.Retain content that is not related to incremental development but important for consistency and clarity.", mmc1)
	DesignProgramCallFlow                    = NewActionNode("Program call flow", "Optional[str]", "Use sequenceDiagram code syntax, COMPLETE and VERY DETAILED, using CLASSES AND API DEFINED ABOVE accurately, covering the CRUD AND INIT of each object, SYNTAX MUST BE CORRECT.", mmc2)
	DesignRefinedProgramCallFlow             = NewActionNode("Refined Program call flow", "str", "Extend the existing sequenceDiagram code syntax with detailed information, accurately covering theCRUD and initialization of each object. Ensure correct syntax usage and reflect the incremental changes introducedin the classes and API defined above. Retain content that is not related to incremental development but important for consistency and clarity.", mmc2)
	DesignAnythingUnclear                    = NewActionNode("Anything UNCLEAR", "str", "Mention unclear project aspects, then try to clarify it.", "Clarification needed on third-party API integration, ...")

	DesignAPINode = ActionNodeFromChildren("DesignAPI", []*ActionNode{
		DesignImplementationApproach,
		// Project name intentionally omitted to match Python.
		DesignFileList,
		DesignDataStructuresAndInterfaces,
		DesignProgramCallFlow,
		DesignAnythingUnclear,
	})
	RefinedDesignNode = ActionNodeFromChildren("RefinedDesignAPI", []*ActionNode{
		DesignRefinedImplementationApproach,
		DesignRefinedFileList,
		DesignRefinedDataStructuresAndInterfaces,
		DesignRefinedProgramCallFlow,
		DesignAnythingUnclear,
	})
)
