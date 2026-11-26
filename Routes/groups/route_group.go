package groups

type apiGroup struct {
	ArticleGroup iArticleGroup
	Example      iExampleGroup
}

var RoutesGroupCollection = apiGroup{
	ArticleGroup: newArticleRouterGroup(),
	Example:      newExampleGroup(),
}
