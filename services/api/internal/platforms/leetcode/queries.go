package leetcode

const profileQuery = `
query leetcodeProfile($username: String!, $recentLimit: Int!) {
  matchedUser(username: $username) {
    username
    profile {
      realName
      userAvatar
      ranking
      reputation
    }
    submitStatsGlobal {
      acSubmissionNum {
        difficulty
        count
        submissions
      }
    }
    languageProblemCount {
      languageName
      problemsSolved
    }
    tagProblemCounts {
      fundamental {
        tagName
        tagSlug
        problemsSolved
      }
      intermediate {
        tagName
        tagSlug
        problemsSolved
      }
      advanced {
        tagName
        tagSlug
        problemsSolved
      }
    }
    badges {
      displayName
      icon
    }
  }
  userContestRanking(username: $username) {
    attendedContestsCount
    rating
    globalRanking
    topPercentage
  }
  recentSubmissionList(username: $username, limit: $recentLimit) {
    id
    title
    titleSlug
    timestamp
    statusDisplay
    lang
  }
}
`
